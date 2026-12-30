use protocol::{DocumentPath, PaneId};
use store::{DocumentText, Documents, FileDone, FileError};

use crate::panes::documents::document_request::DocumentRequest;
use crate::panes::documents::document_requests::DocumentRequests;
use crate::panes::documents::document_source::{NOT_FOUND, save_failed};
use crate::panes::saved_file::SavedFile;

pub(in crate::panes) fn checked_into(
    requests: DocumentRequests,
    pane: PaneId,
    path: DocumentPath,
) -> FileDone<DocumentText> {
    Box::new(move |result| requests(checked_request(pane, path, result)))
}

fn checked_request(
    pane: PaneId,
    path: DocumentPath,
    result: Result<DocumentText, FileError>,
) -> DocumentRequest {
    let taken = |pane, path| DocumentRequest::SaveAsTaken { pane, path };
    let Err(error) = result else {
        return taken(pane, path);
    };
    let status = error.refusal().0;
    if status == NOT_FOUND {
        return DocumentRequest::SaveAsFree { pane, path };
    }
    let found = status == TOO_LARGE || Documents::text_of_non_utf8(&error).is_some();
    if found {
        return taken(pane, path);
    }
    name_unchecked(pane, &error)
}

pub(in crate::panes) fn name_unchecked(
    pane: PaneId,
    error: &dyn std::fmt::Display,
) -> DocumentRequest {
    let reason = error.to_string();
    DocumentRequest::SaveAsFailed { pane, reason }
}

pub(in crate::panes) fn reread_into(
    requests: DocumentRequests,
    pane: PaneId,
    (since, gone): (crate::SaveMark, DocumentRequest),
) -> FileDone<DocumentText> {
    Box::new(move |result| send_all(&requests, reread_requests(pane, (since, gone), result)))
}

fn reread_requests(
    pane: PaneId,
    (since, gone): (crate::SaveMark, DocumentRequest),
    result: Result<DocumentText, FileError>,
) -> Vec<DocumentRequest> {
    let still_gone = matches!(gone, DocumentRequest::StillGone { .. });
    let back = result.is_ok() && still_gone;
    let release = back.then(|| DocumentRequest::SaveAbandoned { pane: pane.clone() });
    let said = reread_request(pane, (since, gone), result);
    std::iter::once(said).chain(release).collect()
}

fn send_all(
    requests: &DocumentRequests,
    said: Vec<DocumentRequest>,
) {
    for request in said {
        requests(request);
    }
}

fn reread_request(
    pane: PaneId,
    (since, gone): (crate::SaveMark, DocumentRequest),
    result: Result<DocumentText, FileError>,
) -> DocumentRequest {
    let error = match result {
        Ok(text) => {
            let read = DocumentRequest::DiskRead { pane, text, since };
            return read;
        },
        Err(error) => error,
    };
    if error.refusal().0 == NOT_FOUND {
        return gone;
    }
    reread_failed(pane, &error)
}

pub(in crate::panes) fn reread_failed(
    pane: PaneId,
    error: &dyn std::fmt::Display,
) -> DocumentRequest {
    let reason = error.to_string();
    DocumentRequest::RereadFailed { pane, reason }
}

const DOCUMENT_CHANGED: &str = "document_changed";
const TOO_LARGE: u16 = 413;

pub(in crate::panes) fn saved_into(
    requests: DocumentRequests,
    pane: PaneId,
    text: String,
) -> FileDone<Option<String>> {
    Box::new(move |result| requests(saved_request(pane, text, result)))
}

fn saved_request(
    pane: PaneId,
    text: String,
    result: Result<Option<String>, FileError>,
) -> DocumentRequest {
    let error = match result {
        Ok(version) => {
            let text = DocumentText { text, version };
            return DocumentRequest::Saved { pane, text };
        },
        Err(error) => error,
    };
    if error.refusal().1 == Some(DOCUMENT_CHANGED) {
        return DocumentRequest::SaveConflicted { pane };
    }
    save_failed(pane, &error)
}

pub(in crate::panes) fn saved_as_into(
    requests: DocumentRequests,
    pane: PaneId,
    saved: SavedFile,
) -> FileDone<Option<String>> {
    Box::new(move |result| requests(saved_as_request(pane, saved, result)))
}

fn saved_as_request(
    pane: PaneId,
    saved: SavedFile,
    result: Result<Option<String>, FileError>,
) -> DocumentRequest {
    let version = match result {
        Ok(version) => version,
        Err(error) => return save_failed(pane, &error),
    };
    let saved = SavedFile { version, ..saved };
    DocumentRequest::SavedAs { pane, saved }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn refused(
        status: u16,
        code: Option<&str>,
    ) -> FileError {
        FileError::Daemon(store::Error::Daemon(daemonapi::Error::Refused {
            path: "/v1/documents/content".into(),
            status,
            code: code.map(Into::into),
            message: "refused".into(),
            data: Box::default(),
        }))
    }

    #[test]
    fn a_reread_says_what_became_of_the_save() {
        let pane = PaneId::new("f1").unwrap();
        let gone = DocumentRequest::StillGone { pane: pane.clone() };
        let ask = |result| {
            let since = crate::SaveMark::default();
            reread_requests(pane.clone(), (since, gone.clone()), result)
        };
        let missing = ask(Err(refused(404, None)));
        assert_eq!(missing, std::slice::from_ref(&gone));
        assert!(matches!(
            ask(Err(refused(413, None)))[..],
            [DocumentRequest::RereadFailed { .. }]
        ));
        let back = ask(Ok("back".into()));
        let released = DocumentRequest::SaveAbandoned { pane: pane.clone() };
        assert!(
            matches!(
                &back[..],
                [DocumentRequest::DiskRead { .. }, last] if *last == released
            ),
            "found again: {back:?}"
        );
    }

    #[test]
    fn only_a_missing_file_leaves_a_name_free_and_no_answer_is_a_failed_save() {
        let pane = PaneId::new("f1").unwrap();
        let path = DocumentPath::new("a.rs").unwrap();
        let cases = [
            (Ok("theirs".into()), "taken"),
            (Err(refused(404, None)), "free"),
            (Err(refused(400, None)), "failed"),
            (Err(refused(403, None)), "failed"),
            (Err(refused(500, None)), "failed"),
            (Err(refused(413, None)), "taken"),
            (Err(refused(0, None)), "failed"),
        ];
        for (read, expected) in cases {
            let said = match checked_request(pane.clone(), path.clone(), read) {
                DocumentRequest::SaveAsTaken { .. } => "taken",
                DocumentRequest::SaveAsFree { .. } => "free",
                DocumentRequest::SaveAsFailed { .. } => "failed",
                _ => "other",
            };
            assert_eq!(said, expected);
        }
    }

    #[test]
    fn a_write_the_disk_moved_under_is_a_conflict_and_any_other_refusal_a_failure() {
        let pane = PaneId::new("f1").unwrap();
        let conflicted = saved_request(
            pane.clone(),
            "a".into(),
            Err(refused(409, Some("document_changed"))),
        );
        let expected = DocumentRequest::SaveConflicted { pane: pane.clone() };
        assert_eq!(conflicted, expected);
        let failed = saved_request(
            pane.clone(),
            "a".into(),
            Err(refused(409, Some("name_taken"))),
        );
        assert!(matches!(failed, DocumentRequest::SaveFailed { .. }));
    }
}

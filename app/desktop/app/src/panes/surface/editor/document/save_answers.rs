use protocol::PaneId;
use store::{DocumentText, FileDone, FileError};

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::editor::document::document_source::{NOT_FOUND, save_failed};
use crate::panes::surface::editor::document::saved_file::SavedFile;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;

pub(super) fn reread_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    (since, gone): (editorview::SaveMark, DocumentRequest),
) -> FileDone<DocumentText> {
    Box::new(move |result| send_all(&requests, reread_requests(pane, (since, gone), result)))
}

fn reread_requests(
    pane: PaneId,
    (since, gone): (editorview::SaveMark, DocumentRequest),
    result: Result<DocumentText, FileError>,
) -> Vec<ShellRequest> {
    let still_gone = matches!(gone, DocumentRequest::StillGone { .. });
    let back = result.is_ok() && still_gone;
    let release = back.then(|| ShellRequest::SaveAbandoned(pane.clone()));
    let said = reread_request(pane, (since, gone), result);
    std::iter::once(said).chain(release).collect()
}

fn send_all(
    requests: &async_channel::Sender<ShellRequest>,
    said: Vec<ShellRequest>,
) {
    for request in said {
        send(requests, request);
    }
}

fn reread_request(
    pane: PaneId,
    (since, gone): (editorview::SaveMark, DocumentRequest),
    result: Result<DocumentText, FileError>,
) -> ShellRequest {
    let error = match result {
        Ok(text) => {
            let read = DocumentRequest::DiskRead { pane, text, since };
            return ShellRequest::Document(read);
        },
        Err(error) => error,
    };
    if error.refusal().0 == NOT_FOUND {
        return ShellRequest::Document(gone);
    }
    reread_failed(pane, &error)
}

pub(super) fn reread_failed(
    pane: PaneId,
    error: &dyn std::fmt::Display,
) -> ShellRequest {
    let reason = error.to_string();
    ShellRequest::Document(DocumentRequest::RereadFailed { pane, reason })
}

const DOCUMENT_CHANGED: &str = "document_changed";

pub(super) fn saved_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    text: String,
) -> FileDone<Option<String>> {
    Box::new(move |result| send(&requests, saved_request(pane, text, result)))
}

fn saved_request(
    pane: PaneId,
    text: String,
    result: Result<Option<String>, FileError>,
) -> ShellRequest {
    let error = match result {
        Ok(version) => {
            let text = DocumentText { text, version };
            return ShellRequest::Document(DocumentRequest::Saved { pane, text });
        },
        Err(error) => error,
    };
    if error.refusal().1 == Some(DOCUMENT_CHANGED) {
        return ShellRequest::Document(DocumentRequest::SaveConflicted { pane });
    }
    save_failed(pane, &error)
}

pub(super) fn saved_as_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    saved: SavedFile,
) -> FileDone<Option<String>> {
    Box::new(move |result| send(&requests, saved_as_request(pane, saved, result)))
}

fn saved_as_request(
    pane: PaneId,
    saved: SavedFile,
    result: Result<Option<String>, FileError>,
) -> ShellRequest {
    let version = match result {
        Ok(version) => version,
        Err(error) => return save_failed(pane, &error),
    };
    let saved = SavedFile { version, ..saved };
    ShellRequest::Document(DocumentRequest::SavedAs { pane, saved })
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
            let since = editorview::SaveMark::default();
            reread_requests(pane.clone(), (since, gone.clone()), result)
        };
        let missing = ask(Err(refused(404, None)));
        assert_eq!(missing, [ShellRequest::Document(gone.clone())]);
        assert!(matches!(
            ask(Err(refused(413, None)))[..],
            [ShellRequest::Document(DocumentRequest::RereadFailed { .. })]
        ));
        let back = ask(Ok("back".into()));
        let released = ShellRequest::SaveAbandoned(pane.clone());
        assert!(
            matches!(
                &back[..],
                [ShellRequest::Document(DocumentRequest::DiskRead { .. }), last] if *last == released
            ),
            "found again: {back:?}"
        );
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
        assert_eq!(conflicted, ShellRequest::Document(expected));
        let failed = saved_request(
            pane.clone(),
            "a".into(),
            Err(refused(409, Some("name_taken"))),
        );
        assert!(matches!(
            failed,
            ShellRequest::Document(DocumentRequest::SaveFailed { .. })
        ));
    }
}

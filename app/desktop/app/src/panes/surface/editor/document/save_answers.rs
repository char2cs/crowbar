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
    Box::new(move |result| answer_reread(&requests, pane, (since, gone), result))
}

fn answer_reread(
    requests: &async_channel::Sender<ShellRequest>,
    pane: PaneId,
    (since, gone): (editorview::SaveMark, DocumentRequest),
    result: Result<DocumentText, FileError>,
) {
    let still_gone = matches!(gone, DocumentRequest::StillGone { .. });
    let back = result.is_ok() && still_gone;
    let release = back.then(|| ShellRequest::SaveAbandoned(pane.clone()));
    send(requests, reread_request(pane, (since, gone), result));
    if let Some(said) = release {
        send(requests, said);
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
    save_failed(pane, &error)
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
    fn a_reread_that_fails_is_a_failed_save_unless_the_file_is_gone() {
        let pane = PaneId::new("f1").unwrap();
        let gone = DocumentRequest::StillGone { pane: pane.clone() };
        let ask = |status| {
            let since = editorview::SaveMark::default();
            let answer = Err(refused(status, None));
            reread_request(pane.clone(), (since, gone.clone()), answer)
        };
        assert_eq!(ask(404), ShellRequest::Document(gone.clone()));
        assert!(matches!(
            ask(413),
            ShellRequest::Document(DocumentRequest::SaveFailed { .. })
        ));
    }

    #[test]
    fn a_file_found_again_releases_the_save_that_waited_to_recreate_it() {
        let pane = PaneId::new("f1").unwrap();
        let (requests, heard) = async_channel::unbounded();
        let gone = DocumentRequest::StillGone { pane: pane.clone() };
        let since = editorview::SaveMark::default();
        answer_reread(&requests, pane.clone(), (since, gone), Ok("back".into()));
        assert!(matches!(
            heard.try_recv(),
            Ok(ShellRequest::Document(DocumentRequest::DiskRead { .. }))
        ));
        assert_eq!(heard.try_recv(), Ok(ShellRequest::SaveAbandoned(pane)));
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

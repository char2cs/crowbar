use protocol::{DocumentPath, PaneId};
use store::{DocumentText, Documents, FileDone, FileError};

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;

pub(super) const NOT_FOUND: u16 = 404;
const CONFLICT: u16 = 409;

pub(crate) type SharedSource = std::rc::Rc<dyn DocumentSource>;

pub(crate) trait DocumentSource {
    fn read(
        &self,
        chat: &str,
        file: &DocumentPath,
        done: FileDone<DocumentText>,
    ) -> Result<(), store::Error>;

    fn write(
        &self,
        target: (&str, &DocumentPath),
        content: (&str, Option<&str>),
        done: FileDone<Option<String>>,
    ) -> Result<(), store::Error>;
}

impl DocumentSource for Documents {
    fn read(
        &self,
        chat: &str,
        file: &DocumentPath,
        done: FileDone<DocumentText>,
    ) -> Result<(), store::Error> {
        Documents::read(self, chat, file, done)
    }

    fn write(
        &self,
        target: (&str, &DocumentPath),
        content: (&str, Option<&str>),
        done: FileDone<Option<String>>,
    ) -> Result<(), store::Error> {
        Documents::write(self, target, content, done)
    }
}

pub(super) fn answer_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    file: DocumentPath,
) -> FileDone<DocumentText> {
    Box::new(move |result| {
        let read = result.map_err(|error| failure_of(&file, &error));
        send(
            &requests,
            ShellRequest::Document(DocumentRequest::Read { pane, read }),
        );
    })
}

pub(super) fn disk_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    (file, since): (DocumentPath, editorview::SaveMark),
) -> FileDone<DocumentText> {
    Box::new(move |result| send_some(&requests, disk_request(pane, (&file, since), result)))
}

pub(super) fn compared_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    (file, since): (DocumentPath, editorview::SaveMark),
) -> FileDone<DocumentText> {
    Box::new(move |result| {
        let failed = DocumentRequest::CompareFailed { pane: pane.clone() };
        let heard = disk_request(pane, (&file, since), result);
        send(&requests, heard.unwrap_or(ShellRequest::Document(failed)));
    })
}

fn send_some(
    requests: &async_channel::Sender<ShellRequest>,
    request: Option<ShellRequest>,
) {
    if let Some(request) = request {
        send(requests, request);
    }
}

fn disk_request(
    pane: PaneId,
    (file, since): (&DocumentPath, editorview::SaveMark),
    result: Result<DocumentText, FileError>,
) -> Option<ShellRequest> {
    let error = match result {
        Ok(text) => {
            let read = DocumentRequest::DiskRead { pane, text, since };
            return Some(ShellRequest::Document(read));
        },
        Err(error) => error,
    };
    let gone = error.refusal().0 == NOT_FOUND;
    let unreadable = gone || Documents::text_of_non_utf8(&error).is_some();
    if !unreadable && !since.asks_autosave() {
        tracing::debug!(%error, %pane, "a file changed on disk and did not read");
        return None;
    }
    let failure = failure_of(file, &error);
    Some(ShellRequest::Document(DocumentRequest::DiskMissing {
        pane,
        failure,
        since,
    }))
}

fn failure_of(
    file: &DocumentPath,
    error: &FileError,
) -> editor::OpenFailure {
    if let Some(shown) = Documents::text_of_non_utf8(error) {
        return editor::OpenFailure::not_utf8(file.as_str(), shown);
    }
    let (status, code) = error.refusal();
    if status == CONFLICT {
        return editor::OpenFailure::refused(&error.to_string());
    }
    editor::OpenFailure::of(file.as_str(), status, code)
}

pub(crate) fn save_failed(
    pane: PaneId,
    error: &dyn std::fmt::Display,
) -> ShellRequest {
    let reason = error.to_string();
    ShellRequest::Document(DocumentRequest::SaveFailed { pane, reason })
}

#[cfg(test)]
mod tests {
    use crate::system::test_support::FakeDocuments;

    use super::*;

    const PATH: &str = "src/a.ts";

    #[test]
    fn a_read_reaches_the_shell_and_a_refusal_says_why_as_develop_does() {
        let documents = FakeDocuments::default();
        documents.loading("c1");
        documents.refusing(PATH, 413);
        let (requests, heard) = async_channel::unbounded();
        let (pane, file) = (PaneId::new("f1").unwrap(), DocumentPath::new(PATH).unwrap());
        let done = answer_into(requests, pane.clone(), file.clone());
        documents.read("c1", &file, done).unwrap();
        let refused = editor::OpenFailure::of(PATH, 413, None);
        let expected = ShellRequest::Document(DocumentRequest::Read {
            pane,
            read: Err(refused),
        });
        assert_eq!(heard.try_recv().unwrap(), expected);
    }

    #[test]
    fn a_read_refused_for_a_conflict_says_the_daemon_s_words() {
        let documents = FakeDocuments::default();
        documents.loading("c1");
        documents.refusing(PATH, 409);
        let (requests, heard) = async_channel::unbounded();
        let (pane, file) = (PaneId::new("f1").unwrap(), DocumentPath::new(PATH).unwrap());
        let done = answer_into(requests, pane, file.clone());
        documents.read("c1", &file, done).unwrap();
        let said = match heard.try_recv().unwrap() {
            ShellRequest::Document(DocumentRequest::Read { read, .. }) => read.err(),
            _ => None,
        };
        let title = said.as_ref().map(editor::OpenFailure::title);
        assert_eq!(title, Some("Can't open file"));
    }
}

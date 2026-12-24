use protocol::{DocumentPath, PaneId};
use store::{Documents, FileDone, FileError};

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::editor::document::saved_file::SavedFile;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;

pub(super) const NOT_FOUND: u16 = 404;

pub(crate) type SharedSource = std::rc::Rc<dyn DocumentSource>;

pub(crate) trait DocumentSource {
    fn read(
        &self,
        chat: &str,
        file: &DocumentPath,
        done: FileDone<String>,
    ) -> Result<(), store::Error>;

    fn write(
        &self,
        target: (&str, &DocumentPath),
        text: &str,
        done: FileDone<()>,
    ) -> Result<(), store::Error>;
}

impl DocumentSource for Documents {
    fn read(
        &self,
        chat: &str,
        file: &DocumentPath,
        done: FileDone<String>,
    ) -> Result<(), store::Error> {
        Documents::read(self, chat, file, done)
    }

    fn write(
        &self,
        target: (&str, &DocumentPath),
        text: &str,
        done: FileDone<()>,
    ) -> Result<(), store::Error> {
        Documents::write(self, target, text, done)
    }
}

pub(super) fn answer_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    file: DocumentPath,
) -> FileDone<String> {
    Box::new(move |result| {
        let read = result.map_err(|error| failure_of(&file, &error));
        send(
            &requests,
            ShellRequest::Document(DocumentRequest::Read { pane, read }),
        );
    })
}

pub(super) fn saved_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    text: String,
) -> FileDone<()> {
    Box::new(move |result| {
        let request = match result {
            Ok(()) => ShellRequest::Document(DocumentRequest::Saved { pane, text }),
            Err(error) => save_failed(pane, &error),
        };
        send(&requests, request);
    })
}

pub(super) fn disk_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    (file, since): (DocumentPath, editorview::SaveMark),
) -> FileDone<String> {
    Box::new(move |result| send_some(&requests, disk_request(pane, (&file, since), result)))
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
    result: Result<String, FileError>,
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
    editor::OpenFailure::of(file.as_str(), status, code)
}

pub(super) fn saved_as_into(
    requests: async_channel::Sender<ShellRequest>,
    pane: PaneId,
    saved: SavedFile,
) -> FileDone<()> {
    Box::new(move |result| {
        let request = match result {
            Ok(()) => ShellRequest::Document(DocumentRequest::SavedAs { pane, saved }),
            Err(error) => save_failed(pane, &error),
        };
        send(&requests, request);
    })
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
}

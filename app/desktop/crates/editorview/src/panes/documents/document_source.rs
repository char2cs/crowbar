use protocol::{DocumentPath, PaneId};
use store::{DocumentText, Documents, FileDone, FileError};

use crate::panes::documents::document_request::DocumentRequest;
use crate::panes::documents::document_requests::DocumentRequests;

pub(in crate::panes) const NOT_FOUND: u16 = 404;

pub type SharedSource = std::rc::Rc<dyn DocumentSource>;

pub trait DocumentSource {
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

pub(in crate::panes) fn answer_into(
    requests: DocumentRequests,
    pane: PaneId,
    file: DocumentPath,
) -> FileDone<DocumentText> {
    Box::new(move |result| {
        let read = result.map_err(|error| failure_of(&file, &error));
        requests(DocumentRequest::Read { pane, read });
    })
}

pub(in crate::panes) fn disk_into(
    requests: DocumentRequests,
    pane: PaneId,
    (file, since): (DocumentPath, crate::SaveMark),
) -> FileDone<DocumentText> {
    Box::new(move |result| send_some(&requests, disk_request(pane, (&file, since), result)))
}

pub(in crate::panes) fn compared_into(
    requests: DocumentRequests,
    pane: PaneId,
    (file, since): (DocumentPath, crate::SaveMark),
) -> FileDone<DocumentText> {
    Box::new(move |result| {
        let failed = DocumentRequest::CompareFailed { pane: pane.clone() };
        let heard = disk_request(pane, (&file, since), result);
        requests(heard.unwrap_or(failed));
    })
}

fn send_some(
    requests: &DocumentRequests,
    request: Option<DocumentRequest>,
) {
    if let Some(request) = request {
        requests(request);
    }
}

fn disk_request(
    pane: PaneId,
    (file, since): (&DocumentPath, crate::SaveMark),
    result: Result<DocumentText, FileError>,
) -> Option<DocumentRequest> {
    let error = match result {
        Ok(text) => {
            let read = DocumentRequest::DiskRead { pane, text, since };
            return Some(read);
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
    Some(DocumentRequest::DiskMissing {
        pane,
        failure,
        since,
    })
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

pub(in crate::panes) fn missing(
    pane: PaneId,
    path: &str,
    since: crate::SaveMark,
) -> DocumentRequest {
    let failure = editor::OpenFailure::of(path, NOT_FOUND, None);
    DocumentRequest::DiskMissing {
        pane,
        failure,
        since,
    }
}

#[must_use]
pub fn save_failed(
    pane: PaneId,
    error: &dyn std::fmt::Display,
) -> DocumentRequest {
    let reason = error.to_string();
    DocumentRequest::SaveFailed { pane, reason }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::fake::fake_documents::FakeDocuments;
    use crate::panes::fake::idle_editors::heard_by;

    const PATH: &str = "src/a.ts";

    #[test]
    fn a_read_reaches_the_shell_and_a_refusal_says_why_as_develop_does() {
        let documents = FakeDocuments::default();
        documents.loading("c1");
        documents.refusing(PATH, 413);
        let (requests, heard) = async_channel::unbounded();
        let (pane, file) = (PaneId::new("f1").unwrap(), DocumentPath::new(PATH).unwrap());
        let done = answer_into(heard_by(requests), pane.clone(), file.clone());
        documents.read("c1", &file, done).unwrap();
        let refused = editor::OpenFailure::of(PATH, 413, None);
        let expected = DocumentRequest::Read {
            pane,
            read: Err(refused),
        };
        assert_eq!(heard.try_recv().unwrap(), expected);
    }
}

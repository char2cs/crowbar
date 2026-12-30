use std::sync::Arc;

use async_channel::Sender;
use editorview::{DocumentRequest, DocumentRequests};
use terminalview::{TerminalRequest, TerminalRequests};

use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;

pub(crate) fn documents_into(requests: Sender<ShellRequest>) -> DocumentRequests {
    Arc::new(move |request| send(&requests, of_document(request)))
}

pub(crate) fn terminals_into(requests: Sender<ShellRequest>) -> TerminalRequests {
    Arc::new(move |request| send(&requests, of_terminal(request)))
}

fn of_document(request: DocumentRequest) -> ShellRequest {
    match request {
        DocumentRequest::Said(outcome) => ShellRequest::Outcome(outcome),
        request => ShellRequest::Document(request),
    }
}

fn of_terminal(request: TerminalRequest) -> ShellRequest {
    match request {
        TerminalRequest::Event { pane, event } => ShellRequest::Terminal { pane, event },
        TerminalRequest::Session { pane, report } => ShellRequest::TerminalSession { pane, report },
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    #[test]
    fn what_a_file_pane_asks_reaches_the_shell_as_its_own_request() {
        let pane = PaneId::new("f1").unwrap();
        let outcome = store::Outcome::FilesSynced {
            thread: "t1".to_owned(),
        };
        let save = DocumentRequest::Save { pane };
        let cases = [
            (
                DocumentRequest::Said(outcome.clone()),
                ShellRequest::Outcome(outcome),
            ),
            (save.clone(), ShellRequest::Document(save)),
        ];
        let (requests, heard) = async_channel::unbounded();
        let documents = documents_into(requests);
        for (asked, expected) in cases {
            documents(asked);
            assert_eq!(heard.try_recv(), Ok(expected));
        }
    }

    #[test]
    fn what_a_terminal_tells_reaches_the_shell_with_its_pane() {
        let pane = PaneId::new("t1").unwrap();
        let (requests, heard) = async_channel::unbounded();
        let event = terminalview::Event::Bell;
        terminals_into(requests)(TerminalRequest::Event {
            pane: pane.clone(),
            event: event.clone(),
        });
        let expected = ShellRequest::Terminal { pane, event };
        assert_eq!(heard.try_recv(), Ok(expected));
    }
}

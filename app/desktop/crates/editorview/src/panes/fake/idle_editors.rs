use std::rc::Rc;

use crate::panes::documents::document_request::DocumentRequest;
use crate::panes::documents::document_requests::DocumentRequests;
use crate::panes::editor_panes::{ChatReads, EditorPanes};
use crate::panes::fake::fake_documents::FakeDocuments;
use crate::panes::fake::fake_servers::FakeServers;
use crate::panes::fake::memory_draft_file::{MemoryDraftFile, memory_drafts};

pub fn heard_by(queue: async_channel::Sender<DocumentRequest>) -> DocumentRequests {
    std::sync::Arc::new(move |request| queue.try_send(request).unwrap_or_default())
}

pub fn idle_editors() -> EditorPanes {
    let chats = ChatReads {
        locks: Rc::new(|_| None),
        workspaces: Rc::new(|_| None),
        listed: Rc::new(|_| false),
        servers: FakeServers::default().servers(),
    };
    let drafts = memory_drafts(&MemoryDraftFile::default());
    EditorPanes::new(
        Rc::new(FakeDocuments::default()),
        chats,
        drafts,
        std::sync::Arc::new(|_| {}),
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn idle_editors_hold_no_file_and_what_is_asked_is_heard() {
        let pane = protocol::PaneId::new("p1").unwrap();
        assert!(!idle_editors().contains(&pane));
        let (queue, asked) = async_channel::unbounded();
        heard_by(queue)(DocumentRequest::Retry { pane });
        let heard = asked.try_recv().unwrap();
        assert!(matches!(heard, DocumentRequest::Retry { .. }));
    }
}

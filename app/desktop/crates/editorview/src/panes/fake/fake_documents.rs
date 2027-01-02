use std::cell::RefCell;
use std::collections::{BTreeMap, VecDeque};

mod departures;
mod held;
mod serving;

use held::Held;

type Answer = Result<String, u16>;
#[derive(Default)]
pub struct FakeDocuments {
    chats: RefCell<Vec<String>>,
    departed: RefCell<Vec<String>>,
    removed: RefCell<Vec<String>>,
    files: RefCell<BTreeMap<String, Answer>>,
    reads: RefCell<Vec<String>>,
    writes: RefCell<Vec<(String, String)>>,
    held: RefCell<Option<VecDeque<Held>>>,
    bases: RefCell<Vec<Option<String>>>,
    drafts: crate::panes::fake::memory_draft_file::MemoryDraftFile,
    servers: crate::panes::fake::fake_servers::FakeServers,
}

impl FakeDocuments {
    pub fn holding(
        &self,
        path: &str,
        text: &str,
    ) {
        self.files
            .borrow_mut()
            .insert(path.to_owned(), Ok(text.to_owned()));
    }

    pub fn refusing(
        &self,
        path: &str,
        status: u16,
    ) {
        self.files.borrow_mut().insert(path.to_owned(), Err(status));
    }

    pub fn reads(&self) -> Vec<String> {
        self.reads.borrow().clone()
    }

    pub fn writes(&self) -> Vec<(String, String)> {
        self.writes.borrow().clone()
    }

    pub fn text_of(
        &self,
        path: &str,
    ) -> String {
        let held = self.files.borrow().get(path).cloned();
        held.and_then(Result::ok).unwrap_or_default()
    }

    pub fn bases(&self) -> Vec<Option<String>> {
        self.bases.borrow().clone()
    }

    pub fn version_of(text: &str) -> String {
        format!("v:{text}")
    }

    pub fn drafts(&self) -> crate::panes::fake::memory_draft_file::MemoryDraftFile {
        self.drafts.clone()
    }

    pub fn servers(&self) -> crate::panes::fake::fake_servers::FakeServers {
        self.servers.clone()
    }
}

ui::opaque_debug!(FakeDocuments);

#[cfg(test)]
mod tests {
    use protocol::DocumentPath;

    use super::*;
    use crate::panes::documents::document_source::DocumentSource as _;

    fn telling(
        ended: async_channel::Sender<Option<String>>
    ) -> store::FileDone<store::DocumentText> {
        Box::new(move |read| {
            let text = read.ok().map(|read| read.text);
            ended.try_send(text).unwrap();
        })
    }

    #[test]
    fn a_file_is_read_as_it_was_given() {
        let documents = FakeDocuments::default();
        documents.loading("c1");
        documents.holding("a.rs", "text");
        documents.refusing("b.rs", 413);
        let (ended, ends) = async_channel::unbounded();
        for name in ["a.rs", "b.rs", "c.rs"] {
            let ended = ended.clone();
            let done = telling(ended);
            let file = DocumentPath::new(name).unwrap();
            documents.read("c1", &file, done).unwrap();
        }
        let read: Vec<_> = std::iter::from_fn(|| ends.try_recv().ok()).collect();
        assert_eq!(read, [Some("text".to_owned()), None, None]);
        assert_eq!(documents.reads(), ["a.rs", "b.rs", "c.rs"]);
    }
}

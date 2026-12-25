use std::cell::RefCell;
use std::collections::{BTreeMap, VecDeque};
use std::rc::Rc;

use protocol::DocumentPath;
use store::{DocumentText, FileDone, FileError};

use crate::panes::surface::editor::document::document_source::DocumentSource;
use crate::panes::surface::editor::document::editor_panes::EditorPanes;

type Answer = Result<String, u16>;
struct Held {
    done: FileDone<Option<String>>,
    version: Option<String>,
    path: String,
    before: Option<Answer>,
}

const CHANGED: u16 = 409;

#[derive(Default)]
pub(crate) struct FakeDocuments {
    chats: RefCell<Vec<String>>,
    departed: RefCell<Vec<String>>,
    folderless: RefCell<Vec<String>>,
    removed: RefCell<Vec<String>>,
    files: RefCell<BTreeMap<String, Answer>>,
    reads: RefCell<Vec<String>>,
    writes: RefCell<Vec<(String, String)>>,
    held: RefCell<Option<VecDeque<Held>>>,
    bases: RefCell<Vec<Option<String>>>,
    drafts: crate::system::test_support::MemoryDraftFile,
    servers: crate::system::test_support::FakeServers,
}

impl FakeDocuments {
    pub(crate) fn loading(
        &self,
        chat: &str,
    ) {
        self.chats.borrow_mut().push(chat.to_owned());
    }

    pub(crate) fn depart(
        &self,
        chat: &str,
    ) {
        self.departed.borrow_mut().push(chat.to_owned());
    }

    pub(crate) fn depart_without_folder(
        &self,
        chat: &str,
    ) {
        self.depart(chat);
        self.folderless.borrow_mut().push(chat.to_owned());
    }

    fn refuses(
        &self,
        chat: &str,
    ) -> bool {
        self.folderless.borrow().iter().any(|gone| gone == chat)
    }

    pub(crate) fn has_departed(
        &self,
        chat: &str,
    ) -> bool {
        self.departed.borrow().iter().any(|gone| gone == chat)
    }

    pub(crate) fn remove_workspace(
        &self,
        workspace: &str,
    ) {
        self.removed.borrow_mut().push(workspace.to_owned());
    }

    pub(crate) fn lists_workspace(
        &self,
        workspace: &str,
    ) -> bool {
        !self.removed.borrow().iter().any(|gone| gone == workspace)
    }

    pub(crate) fn holding(
        &self,
        path: &str,
        text: &str,
    ) {
        self.files
            .borrow_mut()
            .insert(path.to_owned(), Ok(text.to_owned()));
    }

    pub(crate) fn refusing(
        &self,
        path: &str,
        status: u16,
    ) {
        self.files.borrow_mut().insert(path.to_owned(), Err(status));
    }

    pub(crate) fn reads(&self) -> Vec<String> {
        self.reads.borrow().clone()
    }

    pub(crate) fn writes(&self) -> Vec<(String, String)> {
        self.writes.borrow().clone()
    }

    pub(crate) fn bases(&self) -> Vec<Option<String>> {
        self.bases.borrow().clone()
    }

    pub(crate) fn version_of(text: &str) -> String {
        format!("v:{text}")
    }

    pub(crate) fn hold_writes(&self) {
        self.held.borrow_mut().get_or_insert_default();
    }

    pub(crate) fn finish_write(
        &self,
        status: Result<(), u16>,
    ) {
        let done = self
            .held
            .borrow_mut()
            .as_mut()
            .and_then(VecDeque::pop_front);
        let held = done.expect("a write is held");
        if let (Err(_), Some(before)) = (status, held.before) {
            self.files.borrow_mut().insert(held.path, before);
        }
        (held.done)(status.map(|()| held.version).map_err(refused));
    }

    pub(crate) fn drafts(&self) -> crate::system::test_support::MemoryDraftFile {
        self.drafts.clone()
    }

    pub(crate) fn servers(&self) -> crate::system::test_support::FakeServers {
        self.servers.clone()
    }
}

impl DocumentSource for FakeDocuments {
    fn read(
        &self,
        chat: &str,
        file: &DocumentPath,
        done: FileDone<DocumentText>,
    ) -> Result<(), store::Error> {
        if self.refuses(chat) {
            return Err(store::Error::NoFolder);
        }
        if !self.chats.borrow().iter().any(|known| known == chat) {
            return Err(store::Error::Stream(format!("chat {chat} is not loaded")));
        }
        self.reads.borrow_mut().push(file.as_str().to_owned());
        let answer = self
            .files
            .borrow()
            .get(file.as_str())
            .cloned()
            .unwrap_or(Err(404));
        let read = answer.map(|text| DocumentText {
            version: Some(Self::version_of(&text)),
            text,
        });
        done(read.map_err(refused));
        Ok(())
    }

    fn write(
        &self,
        (chat, file): (&str, &DocumentPath),
        (text, base): (&str, Option<&str>),
        done: FileDone<Option<String>>,
    ) -> Result<(), store::Error> {
        if self.refuses(chat) {
            return Err(store::Error::NoFolder);
        }
        let path = file.as_str().to_owned();
        self.bases.borrow_mut().push(base.map(str::to_owned));
        let on_disk = self.files.borrow().get(&path).cloned();
        let on_disk = on_disk
            .and_then(Result::ok)
            .map(|disk| Self::version_of(&disk));
        if base.is_some() && base != on_disk.as_deref() {
            done(Err(refused(CHANGED)));
            return Ok(());
        }
        self.writes
            .borrow_mut()
            .push((path.clone(), text.to_owned()));
        let before = self
            .files
            .borrow_mut()
            .insert(path.clone(), Ok(text.to_owned()));
        let version = Some(Self::version_of(text));
        match self.held.borrow_mut().as_mut() {
            Some(held) => held.push_back(Held {
                done,
                version,
                path,
                before,
            }),
            None => done(Ok(version)),
        }
        Ok(())
    }
}

fn refused(status: u16) -> FileError {
    FileError::Daemon(store::Error::Daemon(daemonapi::Error::Refused {
        path: "/v1/documents/content".into(),
        status,
        code: (status == CHANGED).then(|| "document_changed".into()),
        message: "refused".into(),
        data: Box::default(),
    }))
}

pub(crate) fn idle_editors() -> EditorPanes {
    let chats = crate::panes::surface::editor::document::editor_panes::ChatReads {
        locks: Rc::new(|_| None),
        workspaces: Rc::new(|_| None),
        listed: Rc::new(|_| false),
        servers: crate::system::test_support::FakeServers::default().servers(),
    };
    let drafts = crate::system::test_support::memory_drafts(
        &crate::system::test_support::MemoryDraftFile::default(),
    );
    EditorPanes::new(
        Rc::new(FakeDocuments::default()),
        chats,
        drafts,
        async_channel::unbounded().0,
    )
}

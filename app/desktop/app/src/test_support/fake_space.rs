use std::cell::{Cell, RefCell};
use std::collections::{BTreeMap, BTreeSet};

use crate::panes::ide::known_chats::KnownChats;
use crate::shell::shell_state::active_space::ActiveSpace;
use crate::shell::shell_state::thread_style::ThreadStyle;

#[derive(Debug, Default)]
pub(crate) struct FakeSpace {
    active: RefCell<String>,
    chats: RefCell<BTreeMap<String, String>>,
    workspaces: RefCell<BTreeMap<String, String>>,
    terminal_first: Cell<bool>,
    deleted: RefCell<BTreeSet<String>>,
}

impl FakeSpace {
    pub(crate) fn select(
        &self,
        space: &str,
    ) {
        space.clone_into(&mut self.active.borrow_mut());
    }

    pub(crate) fn prefer_terminal(&self) {
        self.terminal_first.set(true);
    }

    pub(crate) fn prefer_chat(&self) {
        self.terminal_first.set(false);
    }

    pub(crate) fn delete(
        &self,
        chat: &str,
    ) {
        self.deleted.borrow_mut().insert(chat.to_owned());
    }

    pub(crate) fn know(
        &self,
        (chat, space): (&str, &str),
    ) {
        self.chats
            .borrow_mut()
            .insert(chat.to_owned(), space.to_owned());
    }

    pub(crate) fn know_workspace(
        &self,
        (chat, workspace): (&str, &str),
    ) {
        self.workspaces
            .borrow_mut()
            .insert(chat.to_owned(), workspace.to_owned());
    }
}

impl ActiveSpace for FakeSpace {
    fn active(&self) -> String {
        self.active.borrow().clone()
    }

    fn of_chat(
        &self,
        chat: &str,
    ) -> Option<String> {
        self.chats.borrow().get(chat).cloned()
    }

    fn workspace_of_chat(
        &self,
        chat: &str,
    ) -> Option<String> {
        self.workspaces.borrow().get(chat).cloned()
    }
}

impl KnownChats for FakeSpace {
    fn has_chat(
        &self,
        chat: &str,
    ) -> bool {
        !self.deleted.borrow().contains(chat)
    }
}

impl ThreadStyle for FakeSpace {
    fn drafts_new_threads(&self) -> bool {
        !self.terminal_first.get()
    }
}

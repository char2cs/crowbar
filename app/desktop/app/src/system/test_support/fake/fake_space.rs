use std::cell::RefCell;
use std::collections::{BTreeMap, BTreeSet};

use store::extensions::ViewTarget;

use crate::panes::strip::ide::closed::known_chats::KnownChats;
use crate::shell::shell_state::session::active_space::ActiveSpace;
use crate::shell::shell_state::session::view_source::ViewSource;

#[derive(Debug, Default)]
pub(crate) struct FakeSpace {
    active: RefCell<String>,
    chats: RefCell<BTreeMap<String, String>>,
    workspaces: RefCell<BTreeMap<String, String>>,
    deleted: RefCell<BTreeSet<String>>,
    views: RefCell<BTreeMap<String, ViewTarget>>,
}

impl FakeSpace {
    pub(crate) fn select(
        &self,
        space: &str,
    ) {
        space.clone_into(&mut self.active.borrow_mut());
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

    pub(crate) fn show_view(
        &self,
        (target, view): (&str, ViewTarget),
    ) {
        self.views.borrow_mut().insert(target.to_owned(), view);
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

impl ViewSource for FakeSpace {
    fn thread_view(
        &self,
        chat: &str,
    ) -> Option<ViewTarget> {
        self.views.borrow().get(chat).cloned()
    }

    fn folder_view(
        &self,
        folder: &str,
    ) -> Option<ViewTarget> {
        self.views.borrow().get(folder).cloned()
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

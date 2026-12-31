use std::rc::Rc;

use store::Store;

use crate::panes::chat::chat_language_server::ChatLanguageServer;
use crate::panes::chat::chat_locks::ChatLocks;
use crate::panes::chat::chat_servers::ChatServers;
use crate::panes::chat::chat_workspaces::{ChatWorkspaces, ListedWorkspaces};

pub struct ChatReads {
    pub locks: ChatLocks,
    pub workspaces: ChatWorkspaces,
    pub listed: ListedWorkspaces,
    pub servers: ChatServers,
}

ui::opaque_debug!(ChatReads);

impl ChatReads {
    #[must_use]
    pub fn of(data: &Rc<Store>) -> Self {
        let servers = data.language_servers();
        let (locks, workspaces, listed) = (Rc::clone(data), Rc::clone(data), Rc::clone(data));
        Self {
            locks: Rc::new(move |chat| locks.chat_read_only(chat)),
            workspaces: Rc::new(move |chat| workspaces.chat_workspace(chat)),
            listed: Rc::new(move |workspace| listed.lists_workspace(workspace)),
            servers: ChatLanguageServer::per_chat(servers),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::test_support::data;

    #[test]
    fn a_chat_the_store_does_not_know_is_neither_locked_nor_placed() {
        let data = data();
        let reads = ChatReads::of(&Rc::new(data.store));
        assert_eq!((reads.locks)("c1"), None);
        assert_eq!((reads.workspaces)("c1"), None);
        assert!(!(reads.listed)("w1"));
    }
}

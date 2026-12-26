use crate::panes::surface::editor::chat::chat_locks::ChatLocks;
use crate::panes::surface::editor::chat::chat_servers::ChatServers;
use crate::panes::surface::editor::chat::chat_workspaces::{ChatWorkspaces, ListedWorkspaces};

pub(crate) struct ChatReads {
    pub(crate) locks: ChatLocks,
    pub(crate) workspaces: ChatWorkspaces,
    pub(crate) listed: ListedWorkspaces,
    pub(crate) servers: ChatServers,
}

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

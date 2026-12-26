use protocol::PaneId;

use crate::identity::tab_id::TabId;

#[derive(Debug, Clone, PartialEq)]
pub enum DragSubject {
    Pane(PaneId),
    Chat(String),
    Tab(TabId),
    File { path: String, chat: String },
}

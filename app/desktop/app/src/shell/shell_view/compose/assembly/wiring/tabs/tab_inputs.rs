use crate::panes::strip::ide::tab::tab_scope::TabScope;

#[derive(Debug, PartialEq, Eq)]
pub(crate) struct TabInputs {
    pub(super) layout: u64,
    pub(super) chats: u64,
    pub(super) space: String,
    pub(super) scope: TabScope,
}

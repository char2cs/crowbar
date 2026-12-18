use crate::shell::chats::entry::RowId;
use crate::shell::chats::entry::RowKind;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MoveTarget {
    pub id: RowId,
    pub label: String,
    pub kind: RowKind,
}

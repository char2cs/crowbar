use crate::session::chats::entry::RowId;
use crate::session::chats::entry::RowKind;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MoveTarget {
    pub id: RowId,
    pub label: String,
    pub kind: RowKind,
}

use crate::session::chats::operation::OperationId;
use crate::session::chats::row_display::progress::OperationPhase;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Operation {
    pub label: String,
    pub phase: OperationPhase,
    pub id: Option<OperationId>,
}

use serde_json::Value;

use crate::session::chats::RowId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ModalClose {
    pub row: RowId,
    pub extension: String,
    pub action: String,
    pub operation: String,
    pub values: Option<Value>,
    pub consent: Option<String>,
    pub resume_consent: Option<String>,
    pub holds: bool,
}

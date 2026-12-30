use serde::{Deserialize, Serialize};

use crate::control::payload::{DisplayText, FlowBadge};

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct NewThreadFlow {
    pub question: DisplayText,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub badge: Option<FlowBadge>,
    pub submits: bool,
}

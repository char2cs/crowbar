use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct FlowBadge {
    pub icon: String,
    pub label: DisplayText,
}

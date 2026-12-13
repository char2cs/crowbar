use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;
use crate::control::payload::Segment;
use crate::identity::CommandId;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Chip {
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub icon: Option<DisplayText>,
    pub segments: Vec<Segment>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub tooltip: Option<DisplayText>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub action: Option<CommandId>,
}

use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;
use crate::control::payload::SlotTone;
use crate::identity::CommandId;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Notice {
    pub text: DisplayText,
    pub tone: SlotTone,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub action: Option<CommandId>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub turn_id: Option<DisplayText>,
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    pub params: BTreeMap<String, String>,
}

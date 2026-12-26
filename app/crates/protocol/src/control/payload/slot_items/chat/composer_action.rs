use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;
use crate::identity::CommandId;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ComposerAction {
    pub id: CommandId,
    pub label: DisplayText,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub icon: Option<DisplayText>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub tooltip: Option<DisplayText>,
    pub enabled: bool,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub checked: Option<bool>,
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    pub params: BTreeMap<String, String>,
}

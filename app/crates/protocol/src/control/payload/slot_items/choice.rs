use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Choice {
    pub value: DisplayText,
    pub label: DisplayText,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub icon: Option<DisplayText>,
    pub enabled: bool,
}

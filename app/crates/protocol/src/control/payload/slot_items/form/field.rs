use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;
use crate::control::payload::FieldKind;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Field {
    pub id: DisplayText,
    pub label: DisplayText,
    pub kind: FieldKind,
    #[serde(default)]
    pub required: bool,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub default: Option<DisplayText>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub placeholder: Option<DisplayText>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub pattern: Option<DisplayText>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub show_if: Option<(DisplayText, DisplayText)>,
}

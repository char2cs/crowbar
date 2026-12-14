use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;
use crate::control::payload::SlotTone;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Segment {
    pub text: DisplayText,
    pub tone: SlotTone,
    #[serde(default)]
    pub mono: bool,
}

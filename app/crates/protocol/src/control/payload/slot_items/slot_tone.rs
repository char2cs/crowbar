use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum SlotTone {
    Neutral,
    Muted,
    Positive,
    Negative,
    Warning,
    Accent,
}

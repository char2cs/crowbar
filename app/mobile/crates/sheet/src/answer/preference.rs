use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Preference {
    IncreasedContrast,
    BoldText,
    ReducedMotion,
    HardwareKeyboard,
}

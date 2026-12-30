use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum KeyboardHolder {
    Gpui,
    Web,
    Sheet,
    Nobody,
}

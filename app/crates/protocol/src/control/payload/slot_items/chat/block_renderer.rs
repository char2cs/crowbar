use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct BlockRenderer {
    pub lang: DisplayText,
    pub entry: DisplayText,
}

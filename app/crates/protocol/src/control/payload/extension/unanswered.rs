use serde::{Deserialize, Serialize};

use crate::control::payload::DisplayText;
use crate::identity::ExtensionId;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Unanswered {
    pub extension_id: ExtensionId,
    pub name: DisplayText,
}

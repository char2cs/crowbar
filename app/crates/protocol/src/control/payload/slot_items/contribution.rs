use serde::{Deserialize, Serialize};

use crate::identity::ExtensionId;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Contribution<T> {
    pub extension_id: ExtensionId,
    #[serde(flatten)]
    pub item: T,
}

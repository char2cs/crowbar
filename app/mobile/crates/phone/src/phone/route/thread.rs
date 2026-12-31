use serde::{Deserialize, Serialize};

use crate::phone::route::row_kind::RowKind;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Thread {
    pub space: String,
    pub id: String,
    #[serde(default)]
    pub kind: RowKind,
}

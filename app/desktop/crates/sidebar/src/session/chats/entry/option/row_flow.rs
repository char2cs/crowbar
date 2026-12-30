use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct RowFlow {
    #[serde(rename = "ext")]
    pub extension: String,
    pub id: String,
}

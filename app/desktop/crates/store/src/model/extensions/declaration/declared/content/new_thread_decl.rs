use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Deserialize, Serialize)]
pub struct NewThreadDecl {
    #[serde(default)]
    pub mode: String,
}

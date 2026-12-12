use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Deserialize, Serialize)]
pub struct DirectoryInput {
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub submit: String,
}

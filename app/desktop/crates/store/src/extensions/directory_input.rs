use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct DirectoryInput {
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub submit: String,
}

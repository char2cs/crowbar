use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct NewThreadDecl {
    #[serde(default)]
    pub mode: String,
    #[serde(default)]
    pub flow: String,
}

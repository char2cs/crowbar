use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct ModalDecl {
    pub id: String,
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub entry: String,
    #[serde(default)]
    pub size: String,
    #[serde(default)]
    pub params: Vec<String>,
}

use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct AttachmentTypeDecl {
    pub id: String,
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub icon: String,
    #[serde(default)]
    pub mime: Vec<String>,
    #[serde(default)]
    pub open: String,
}

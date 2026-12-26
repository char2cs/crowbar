use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct ViewDecl {
    pub id: String,
    #[serde(default)]
    pub entry: String,
    #[serde(default, rename = "for")]
    pub applies_to: String,
}

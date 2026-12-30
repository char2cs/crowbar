use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct ViewDecl {
    pub id: String,
    #[serde(default)]
    pub entry: String,
    #[serde(default, rename = "for")]
    pub applies_to: String,
    #[serde(default, rename = "pageShare")]
    pub page_share: Option<u64>,
    #[serde(default)]
    pub narrow: String,
}

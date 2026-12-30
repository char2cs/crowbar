use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct FlowBadgeDecl {
    #[serde(default)]
    pub icon: String,
    #[serde(default)]
    pub label: String,
}

use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
pub(crate) struct ToolView {
    pub name: String,
    #[serde(default)]
    pub description: String,
}

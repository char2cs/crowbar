use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
pub struct ShowIfView {
    pub field: String,
    pub value: String,
}

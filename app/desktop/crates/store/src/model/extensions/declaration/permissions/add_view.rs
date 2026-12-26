use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub(crate) struct AddView {
    pub kind: String,
    pub title: String,
}

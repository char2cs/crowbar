#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct DocumentKey {
    pub(crate) uri: String,
    pub(crate) workspace: Option<String>,
}

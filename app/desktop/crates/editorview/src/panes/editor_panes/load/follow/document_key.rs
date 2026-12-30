#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DocumentKey {
    pub uri: String,
    pub workspace: Option<String>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct SavedFile {
    pub path: protocol::DocumentPath,
    pub text: String,
    pub version: Option<String>,
}

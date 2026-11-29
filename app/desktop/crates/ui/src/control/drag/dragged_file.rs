use std::sync::Arc;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DraggedFile {
    pub path: Arc<str>,
    pub chat: Arc<str>,
}

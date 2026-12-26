#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct DirectoryAsk {
    pub(crate) space: sidebar::ProjectId,
    pub(crate) folder: Option<sidebar::RowId>,
    pub(crate) extension: String,
    pub(crate) action: String,
    pub(crate) title: String,
    pub(crate) submit: String,
}

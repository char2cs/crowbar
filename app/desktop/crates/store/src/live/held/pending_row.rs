#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct PendingRow {
    pub(crate) id: String,
    pub(crate) label: String,
    pub(crate) project: String,
    pub(crate) scope: String,
    pub(crate) parent: String,
    pub(crate) failure: Option<String>,
    pub(crate) operation: Option<String>,
}

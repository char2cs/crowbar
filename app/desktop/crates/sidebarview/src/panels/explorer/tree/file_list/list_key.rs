use sidebar::FileTreeView;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct ListKey {
    pub(crate) stamp: Option<u64>,
    pub(crate) view: FileTreeView,
    pub(crate) query: String,
    pub(crate) draft: Option<String>,
}

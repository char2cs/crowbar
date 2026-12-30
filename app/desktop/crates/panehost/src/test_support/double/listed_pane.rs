#[derive(Debug, Clone, Copy)]
pub(crate) struct ListedPane {
    pub(crate) id: &'static str,
    pub(crate) type_id: &'static str,
    pub(crate) thread: &'static str,
}

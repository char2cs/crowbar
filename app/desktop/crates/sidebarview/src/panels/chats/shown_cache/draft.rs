#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Draft {
    pub(crate) slot: usize,
    pub(crate) owner: usize,
}

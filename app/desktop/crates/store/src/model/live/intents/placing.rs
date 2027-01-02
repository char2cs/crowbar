#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Placing {
    pub(crate) row: String,
    pub(crate) under: String,
    pub(crate) parent: String,
    pub(crate) index: usize,
    pub(crate) following: Vec<String>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Slot {
    pub(crate) parent: String,
    pub(crate) from: String,
    pub(crate) index: usize,
    pub(crate) following: Vec<String>,
}

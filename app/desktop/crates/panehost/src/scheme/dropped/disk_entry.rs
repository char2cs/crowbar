#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct DiskEntry {
    pub(crate) identity: (u64, u64),
    pub(crate) link: bool,
    pub(crate) file: bool,
    pub(crate) len: u64,
}

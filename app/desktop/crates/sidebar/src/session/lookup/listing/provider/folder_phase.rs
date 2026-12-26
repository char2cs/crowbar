#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum FolderPhase {
    NoFolder,
    Loading,
    Listed,
    Unreadable,
}

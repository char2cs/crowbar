#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub enum FolderWrites {
    #[default]
    Allowed,
    Locked,
}

use sidebar::FileKind;
use slotview::Badge;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct FileTreeEntry {
    pub(crate) path: String,
    pub(crate) name: String,
    pub(crate) depth: u8,
    pub(crate) kind: FileKind,
    pub(crate) badges: Vec<Badge>,
    pub(crate) counts: Option<(u32, u32)>,
}

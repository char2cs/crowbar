use slotview::Badge;

use crate::session::lookup::listing::file::FileKind;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct FileRow {
    pub path: String,
    pub name: String,
    pub depth: u8,
    pub kind: FileKind,
    pub badges: Vec<Badge>,
}

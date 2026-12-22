use crate::session::command::icon::icon_source::IconSource;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct FolderIcon {
    pub extension: String,
    pub action: String,
    pub sources: Vec<IconSource>,
}

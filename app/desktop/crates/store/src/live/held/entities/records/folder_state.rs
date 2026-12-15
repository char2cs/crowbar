use serde::Deserialize;

use crate::live::held::entities::records::folder_state_kind::FolderStateKind;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct FolderState {
    pub(crate) kind: FolderStateKind,
    pub(crate) operation: String,
    pub(crate) reason: String,
}

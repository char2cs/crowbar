use serde::Deserialize;

use crate::model::live::held::entities::records::folder::folder_state_kind::FolderStateKind;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct FolderState {
    pub(crate) kind: FolderStateKind,
    pub(crate) operation: String,
    pub(crate) reason: String,
}

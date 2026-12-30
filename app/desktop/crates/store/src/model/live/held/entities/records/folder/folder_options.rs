pub(crate) mod folder_flow;
pub(crate) mod folder_order;

use serde::Deserialize;

use crate::model::live::held::entities::records::folder::folder_options::folder_flow::FolderFlow;
use crate::model::live::held::entities::records::folder::folder_options::folder_order::FolderOrder;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(default)]
pub(crate) struct FolderOptions {
    #[serde(flatten)]
    pub(crate) order: FolderOrder,
    pub(crate) folded: bool,
    pub(crate) attention: String,
    pub(crate) flow: Option<FolderFlow>,
}

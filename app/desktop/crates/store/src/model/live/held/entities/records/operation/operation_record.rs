use daemonapi::Problem;
use serde::Deserialize;

use crate::model::live::held::entities::records::operation::item::Item;
use crate::model::live::held::entities::records::operation::operation_state::OperationState;
use crate::model::live::held::entities::records::operation::progress::Progress;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct OperationRecord {
    pub(crate) id: String,
    pub(crate) kind: String,
    pub(crate) label: String,
    pub(crate) space_id: String,
    pub(crate) folder_id: String,
    pub(crate) thread_id: String,
    pub(crate) state: OperationState,
    pub(crate) progress: Progress,
    pub(crate) items: Vec<Item>,
    pub(crate) error: Option<Problem>,
    pub(crate) dismissed: bool,
    pub(crate) action_id: String,
    pub(crate) created_at: String,
}

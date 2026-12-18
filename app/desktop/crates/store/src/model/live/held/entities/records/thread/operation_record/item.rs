use daemonapi::Problem;
use serde::Deserialize;

use crate::model::live::held::entities::records::thread::operation_record::entity_ref::EntityRef;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct Item {
    #[serde(rename = "ref")]
    pub(crate) target: EntityRef,
    pub(crate) label: String,
    pub(crate) state: String,
    pub(crate) error: Option<Problem>,
    pub(crate) parent_id: Option<String>,
}

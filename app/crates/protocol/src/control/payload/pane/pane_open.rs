pub(crate) mod open_mode;
pub(crate) mod params;

use serde::{Deserialize, Serialize};

use crate::control::payload::{DocumentPath, ExternalUrl, OpenMode, Params};
use crate::identity::PaneTypeId;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct PaneOpen {
    pub type_id: PaneTypeId,
    pub params: Params,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub file: Option<DocumentPath>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub url: Option<ExternalUrl>,
    #[serde(default)]
    pub mode: OpenMode,
}

use serde::{Deserialize, Serialize};

use crate::control::wish::part::file::staged_file_state::StagedFileState;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct StagedFile {
    pub id: String,
    pub name: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub detail: Option<String>,
    pub state: StagedFileState,
}

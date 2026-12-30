use serde::{Deserialize, Serialize};

use crate::sheet::add::file_state::FileState;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct File {
    pub id: String,
    pub name: String,
    pub detail: Option<String>,
    pub state: FileState,
}

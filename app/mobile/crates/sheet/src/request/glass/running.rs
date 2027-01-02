pub(crate) mod running_place;
pub(crate) mod running_row;
pub(crate) mod running_space;
pub(crate) mod running_tile;
pub(crate) mod words;

use serde::{Deserialize, Serialize};

use crate::request::glass::running::running_row::RunningRow;
use crate::request::glass::running::running_space::RunningSpace;
use crate::request::glass::running::words::running_text::RunningText;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Running {
    pub computer: String,
    pub space: String,
    pub rows: Vec<RunningRow>,
    pub more: Option<String>,
    pub spaces: Vec<RunningSpace>,
    pub empty: Option<String>,
    pub search: String,
    pub new_thread: String,
    pub heading: Option<String>,
    pub text: RunningText,
}

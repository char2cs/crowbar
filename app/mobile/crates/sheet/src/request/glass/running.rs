pub(crate) mod running_font;
pub(crate) mod running_part;
pub(crate) mod running_place;
pub(crate) mod running_row;
pub(crate) mod running_space;
pub(crate) mod running_tile;
pub(crate) mod running_tone;

use serde::{Deserialize, Serialize};

use crate::request::glass::running::running_row::RunningRow;
use crate::request::glass::running::running_space::RunningSpace;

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
}

use serde::{Deserialize, Serialize};

use crate::request::glass::running::running_part::RunningPart;
use crate::request::glass::running::running_tile::RunningTile;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct RunningRow {
    pub id: String,
    pub tile: Option<RunningTile>,
    pub name: RunningPart,
    pub detail: Vec<RunningPart>,
    pub badges: Vec<RunningPart>,
    pub spins: bool,
    pub words: Option<String>,
}

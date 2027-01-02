use serde::{Deserialize, Serialize};

use crate::request::glass::running::running_row::RunningRow;
use crate::request::glass::running::running_tile::RunningTile;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct RunningSpace {
    pub id: String,
    pub name: String,
    pub tile: RunningTile,
    pub rows: Vec<RunningRow>,
}

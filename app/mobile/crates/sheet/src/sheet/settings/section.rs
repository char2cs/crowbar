use serde::{Deserialize, Serialize};

use crate::sheet::settings::control::Control;
use crate::sheet::settings::row::Row;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Section {
    pub id: String,
    pub title: Option<String>,
    pub detail: Option<String>,
    pub chooser: Option<Control>,
    pub columns: Vec<String>,
    pub rows: Vec<Row>,
    pub movable: bool,
    pub loading: bool,
}

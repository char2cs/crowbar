use serde::{Deserialize, Serialize};

use crate::part::entry::Entry;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Group {
    pub title: Option<String>,
    pub entries: Vec<Entry>,
}

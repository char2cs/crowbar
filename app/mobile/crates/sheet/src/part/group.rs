use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Group<Item> {
    pub title: Option<String>,
    pub entries: Vec<Item>,
}

use serde::{Deserialize, Serialize};

use crate::part::keyboard::modifier::Modifier;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Shortcut {
    pub id: String,
    pub key: String,
    pub modifiers: Vec<Modifier>,
    pub title: String,
}

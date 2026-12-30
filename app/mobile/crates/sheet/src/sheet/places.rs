use serde::{Deserialize, Serialize};

use crate::part::choice::Choice;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Places {
    pub title: String,
    pub places: Vec<Choice>,
    pub chosen: Option<String>,
}

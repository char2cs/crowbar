use serde::{Deserialize, Serialize};

use crate::part::choice::Choice;
use crate::sheet::places_note::PlacesNote;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Places {
    pub title: String,
    pub places: Vec<Choice>,
    pub chosen: Option<String>,
    pub note: Option<PlacesNote>,
}

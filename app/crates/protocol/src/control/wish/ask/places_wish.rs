use serde::{Deserialize, Serialize};

use crate::control::wish::part::wish_choice::WishChoice;
use crate::control::wish::part::wish_note::WishNote;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct PlacesWish {
    pub title: String,
    pub places: Vec<WishChoice>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub chosen: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub note: Option<WishNote>,
}

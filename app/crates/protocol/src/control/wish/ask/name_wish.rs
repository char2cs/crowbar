use serde::{Deserialize, Serialize};

use crate::control::wish::part::menu::wish_entry::WishEntry;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct NameWish {
    pub title: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub message: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub placeholder: Option<String>,
    pub text: String,
    pub accept: WishEntry,
    pub cancel: WishEntry,
}

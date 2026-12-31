use serde::{Deserialize, Serialize};

use crate::control::wish::part::file::staged_file::StagedFile;
use crate::control::wish::part::file::wish_source::WishSource;
use crate::control::wish::part::menu::wish_entry::WishEntry;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct AddWish {
    pub title: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub note: Option<String>,
    pub sources: Vec<WishSource>,
    pub files: Vec<StagedFile>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub hint: Option<String>,
    pub attach: WishEntry,
}

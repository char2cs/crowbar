use serde::{Deserialize, Serialize};

use crate::control::wish::part::menu::entry_role::EntryRole;
use crate::control::wish::part::wish_icon::WishIcon;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct WishEntry {
    pub id: String,
    pub title: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub detail: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub icon: Option<WishIcon>,
    pub role: EntryRole,
    pub enabled: bool,
}

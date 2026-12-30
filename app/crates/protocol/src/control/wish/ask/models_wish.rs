use serde::{Deserialize, Serialize};

use crate::control::wish::part::wish_choice::WishChoice;
use crate::control::wish::part::wish_provider::WishProvider;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct ModelsWish {
    pub title: String,
    pub providers: Vec<WishProvider>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub provider: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub model: Option<String>,
    pub efforts: Vec<WishChoice>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub effort: Option<String>,
    pub permissions: Vec<WishChoice>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub permission: Option<String>,
}

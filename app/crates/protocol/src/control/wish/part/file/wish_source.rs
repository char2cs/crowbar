use serde::{Deserialize, Serialize};

use crate::control::wish::part::file::source_opens::SourceOpens;
use crate::control::wish::part::wish_icon::WishIcon;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct WishSource {
    pub id: String,
    pub title: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub icon: Option<WishIcon>,
    pub opens: SourceOpens,
}

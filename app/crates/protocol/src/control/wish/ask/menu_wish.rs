use serde::{Deserialize, Serialize};

use crate::control::wish::part::menu::wish_anchor::WishAnchor;
use crate::control::wish::part::menu::wish_group::WishGroup;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct MenuWish {
    pub anchor: WishAnchor,
    pub groups: Vec<WishGroup>,
}

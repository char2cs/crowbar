use serde::Deserialize;

use crate::slots::views::item_view::ItemView;
use crate::slots::views::key_view::KeyView;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct ChangedEntry {
    pub key: KeyView,
    #[serde(default)]
    pub items: Vec<ItemView>,
}

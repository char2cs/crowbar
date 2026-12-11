use serde::Deserialize;

use crate::slots::item_view::ItemView;
use crate::slots::key_view::KeyView;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct ChangedEntry {
    pub key: KeyView,
    #[serde(default)]
    pub items: Vec<ItemView>,
}

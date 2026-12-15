use serde::Deserialize;

use crate::slots::views::item_view::ItemView;

#[derive(Debug, Clone, PartialEq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct EntryView {
    pub owner: String,
    pub target_kind: String,
    pub target_id: String,
    pub surface: String,
    #[serde(default)]
    pub items: Vec<ItemView>,
}

use serde::Deserialize;

use crate::extensions::entry_view::EntryView;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub(crate) struct ContributionsView {
    #[serde(default)]
    pub cursor: u64,
    #[serde(default)]
    pub extensions: Vec<EntryView>,
}

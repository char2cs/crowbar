use serde::Deserialize;

use crate::extensions::views::entry_view::EntryView;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub(crate) struct ContributionsView {
    #[serde(default)]
    pub extensions: Vec<EntryView>,
}

use std::path::{Path, PathBuf};

use layout::{Layout, PaneInstance};

use crate::panes::strip::ide::closed::closed_item::ClosedItem;
use crate::panes::strip::tracking::dirty::draft_views;
use crate::panes::strip::tracking::dirty::retired_panes;

#[derive(Debug, PartialEq)]
pub(crate) struct LoadedLayout {
    pub(crate) layout: Layout,
    pub(crate) dropped: Vec<PaneInstance>,
    pub(crate) closed: Vec<ClosedItem>,
    pub(crate) quarantined: Option<PathBuf>,
    pub(crate) unread: bool,
}

impl LoadedLayout {
    pub(crate) fn tidied(mut self) -> Self {
        let undrafted = draft_views::without_drafts(self.layout);
        let (layout, retired) = retired_panes::without_retired(undrafted);
        self.layout = layout;
        self.dropped.extend(retired);
        self
    }
}

impl From<layout::Restored> for LoadedLayout {
    fn from(mut restored: layout::Restored) -> Self {
        let unread = restored.of_another_version();
        let closed = restored.take_closed().into_iter();
        let closed = closed.filter_map(closed_item).collect();
        let (layout, dropped) = restored.into_parts();
        Self {
            layout,
            dropped,
            closed,
            quarantined: None,
            unread,
        }
    }
}

fn closed_item(stored: serde_json::Value) -> Option<ClosedItem> {
    serde_json::from_value(stored)
        .inspect_err(|error| tracing::warn!(%error, "a saved closed tab could not be read"))
        .ok()
}

pub(crate) fn notice_for(path: &Path) -> String {
    format!(
        "The saved layout could not be read. It was kept as {} and Crowbar started fresh.",
        path.display()
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_closed_entry_that_cannot_be_read_is_skipped_and_the_layout_still_loads() {
        let stored = serde_json::json!({
            "version": layout::SCHEMA_VERSION,
            "tabs": [],
            "shown": {},
            "closed": [{"unknown": 1}, {"file": {"type": "core.editor", "params": {}, "state": null}}],
        });
        let restored = layout::load(stored.to_string().as_bytes()).unwrap();
        let loaded = LoadedLayout::from(restored);
        assert_eq!((loaded.closed.len(), loaded.unread), (1, false));
    }

    #[test]
    fn a_restored_layout_loads_with_nothing_set_aside() {
        let loaded = LoadedLayout::from(layout::Restored::default());
        assert_eq!((loaded.dropped.len(), loaded.quarantined), (0, None));
    }
}

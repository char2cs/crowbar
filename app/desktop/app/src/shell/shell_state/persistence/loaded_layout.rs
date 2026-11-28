use std::path::{Path, PathBuf};

use layout::{Layout, PaneInstance};

#[derive(Debug, PartialEq)]
pub(crate) struct LoadedLayout {
    pub(crate) layout: Layout,
    pub(crate) dropped: Vec<PaneInstance>,
    pub(crate) quarantined: Option<PathBuf>,
    pub(crate) unread: bool,
}

impl From<layout::Restored> for LoadedLayout {
    fn from(restored: layout::Restored) -> Self {
        let unread = restored.of_another_version();
        let (layout, dropped) = restored.into_parts();
        Self {
            layout,
            dropped,
            quarantined: None,
            unread,
        }
    }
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
    fn a_restored_layout_loads_with_nothing_set_aside() {
        let loaded = LoadedLayout::from(layout::Restored::default());
        assert_eq!((loaded.dropped.len(), loaded.quarantined), (0, None));
    }
}

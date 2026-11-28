use std::path::PathBuf;

use layout::{Layout, PaneInstance};

#[derive(Debug, PartialEq)]
pub(crate) struct LoadedLayout {
    pub(crate) layout: Layout,
    pub(crate) dropped: Vec<PaneInstance>,
    pub(crate) quarantined: Option<PathBuf>,
}

impl From<layout::Restored> for LoadedLayout {
    fn from(restored: layout::Restored) -> Self {
        let (layout, dropped) = restored.into_parts();
        Self {
            layout,
            dropped,
            quarantined: None,
        }
    }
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

use serde_json::Value;

use crate::layout::Layout;
use crate::layout::tab::pane_instance::PaneInstance;

#[derive(Debug, Clone, Default, PartialEq)]
pub struct Restored {
    pub(crate) layout: Layout,
    pub(crate) dropped: Vec<PaneInstance>,
    pub(crate) closed: Vec<Value>,
    pub(crate) another_version: bool,
}

impl Restored {
    pub(crate) fn nothing_of_another_version() -> Self {
        Self {
            another_version: true,
            ..Self::default()
        }
    }

    #[must_use]
    pub fn layout(&self) -> &Layout {
        &self.layout
    }

    #[must_use]
    pub fn of_another_version(&self) -> bool {
        self.another_version
    }

    pub fn take_closed(&mut self) -> Vec<Value> {
        std::mem::take(&mut self.closed)
    }

    #[must_use]
    pub fn into_parts(self) -> (Layout, Vec<PaneInstance>) {
        (self.layout, self.dropped)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::layout_fixtures::sample;
    use crate::test_support::tab_fixtures::editor;

    #[test]
    fn a_document_of_another_version_restores_nothing_and_says_so() {
        let restored = Restored::nothing_of_another_version();
        assert!(restored.of_another_version(), "said so");
        assert!(!Restored::default().of_another_version(), "a first run");
        assert_eq!(restored.into_parts(), (Layout::default(), Vec::new()));
    }

    #[test]
    fn the_layout_and_what_it_dropped_come_apart() {
        let restored = Restored {
            layout: sample(),
            dropped: vec![editor("gone")],
            closed: Vec::new(),
            another_version: false,
        };
        assert_eq!(restored.layout(), &sample());
        assert_eq!(restored.into_parts(), (sample(), vec![editor("gone")]));
    }
}

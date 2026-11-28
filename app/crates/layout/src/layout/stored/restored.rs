use crate::layout::Layout;
use crate::layout::tab::pane_instance::PaneInstance;

#[derive(Debug, Clone, Default, PartialEq)]
pub struct Restored {
    pub(crate) layout: Layout,
    pub(crate) dropped: Vec<PaneInstance>,
}

impl Restored {
    #[must_use]
    pub fn layout(&self) -> &Layout {
        &self.layout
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
    fn the_layout_and_what_it_dropped_come_apart() {
        let restored = Restored {
            layout: sample(),
            dropped: vec![editor("gone")],
        };
        assert_eq!(restored.layout(), &sample());
        assert_eq!(restored.into_parts(), (sample(), vec![editor("gone")]));
    }
}

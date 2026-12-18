use layout::Layout;

use crate::panes::strip::ide::closed::closed_item::ClosedItem;

#[derive(Debug, Clone, Default, PartialEq)]
pub(crate) struct LayoutSnapshot {
    pub(crate) layout: Layout,
    pub(crate) closed: Vec<ClosedItem>,
}

impl From<Layout> for LayoutSnapshot {
    fn from(layout: Layout) -> Self {
        Self {
            layout,
            closed: Vec::new(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_bare_layout_has_nothing_closed() {
        let snapshot = LayoutSnapshot::from(Layout::default());
        assert_eq!(snapshot, LayoutSnapshot::default());
    }
}

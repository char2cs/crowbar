use protocol::PaneId;

use crate::ide::pane_group::PaneGroup;
use crate::layout::tree::split::split_node::SplitNode;

impl SplitNode {
    pub(crate) fn groups(&self) -> Vec<&PaneGroup> {
        match self {
            Self::Leaf(group) => vec![group],
            Self::Split { first, second, .. } => [first.groups(), second.groups()].concat(),
        }
    }

    pub(crate) fn take_over_from(
        &mut self,
        current: &[&PaneGroup],
        copies: &[PaneId],
    ) {
        match self {
            Self::Leaf(group) => group.take_over_from(current, copies),
            Self::Split { first, second, .. } => {
                first.take_over_from(current, copies);
                second.take_over_from(current, copies);
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use crate::test_support::split_fixtures::two_by_one;

    #[test]
    fn the_groups_are_listed_in_the_order_they_stand() {
        let tree = two_by_one();
        let tops: Vec<Option<&PaneId>> = tree.groups().iter().map(|group| group.top()).collect();
        let panes = tree.pane_ids();
        assert_eq!(tops, panes.iter().map(Some).collect::<Vec<_>>());
    }
}

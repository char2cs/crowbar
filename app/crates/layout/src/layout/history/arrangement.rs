use std::collections::{BTreeMap, BTreeSet};

use protocol::PaneId;

use crate::ide::pane_group::PaneGroup;
use crate::identity::space_id::SpaceId;
use crate::identity::tab_id::TabId;
use crate::layout::tab::tab_shape::TabShape;
use crate::layout::tree::split::split_node::SplitNode;

#[derive(Debug, Clone, Default, PartialEq)]
pub(crate) struct Arrangement {
    pub(crate) tabs: Vec<TabShape>,
    pub(crate) shown: BTreeMap<SpaceId, TabId>,
}

impl Arrangement {
    pub(crate) fn spaces_changed_in(
        &self,
        after: &Self,
    ) -> BTreeSet<SpaceId> {
        let spaces = self.tabs.iter().chain(&after.tabs).map(|tab| &tab.space);
        let spaces: BTreeSet<&SpaceId> = spaces
            .chain(self.shown.keys())
            .chain(after.shown.keys())
            .collect();
        spaces
            .into_iter()
            .filter(|space| self.of(space) != after.of(space))
            .cloned()
            .collect()
    }

    pub(crate) fn adopt(
        &mut self,
        id: TabId,
        (from, to): (&SpaceId, &SpaceId),
    ) {
        let held = |tab: &&mut TabShape| tab.id == id && &tab.space == from;
        let Some(tab) = self.tabs.iter_mut().find(held) else {
            return;
        };
        tab.space = to.clone();
        let handed = (from, to.clone());
        crate::layout::command::tab_commands::adopt_shown(&mut self.shown, id, handed);
    }

    pub(crate) fn has_room_for(
        &self,
        current: &Self,
    ) -> bool {
        let tops: BTreeSet<&PaneId> = self.groups().filter_map(PaneGroup::top).collect();
        let mut fixed = current.groups().filter_map(PaneGroup::fixed);
        !fixed.any(|pane| tops.contains(pane))
    }

    pub(crate) fn take_over_from(
        &mut self,
        current: &Self,
    ) {
        let chats: BTreeSet<&PaneId> = self.groups().filter_map(PaneGroup::chat).collect();
        let held: Vec<&PaneGroup> = current
            .groups()
            .filter(|group| group.chat().is_some_and(|chat| chats.contains(chat)))
            .collect();
        for tab in &mut self.tabs {
            tab.take_over_from(&held);
        }
    }

    fn groups(&self) -> impl Iterator<Item = &PaneGroup> {
        let trees = self.tabs.iter().filter_map(|tab| tab.tree.as_ref());
        trees.flat_map(SplitNode::groups)
    }

    fn of(
        &self,
        space: &SpaceId,
    ) -> (Vec<&TabShape>, Option<&TabId>) {
        let tabs = self.tabs.iter().filter(|tab| &tab.space == space).collect();
        (tabs, self.shown.get(space))
    }

    pub(crate) fn pane_ids(&self) -> Vec<PaneId> {
        self.tabs
            .iter()
            .filter_map(|tab| tab.tree.as_ref())
            .flat_map(SplitNode::pane_ids)
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::layout::tree::split::split_node::SplitNode;

    fn id(name: &str) -> PaneId {
        PaneId::new(name).unwrap()
    }

    #[test]
    fn pane_ids_lists_the_leaves_of_every_tab() {
        let shape = |tab: u64, pane: &str| TabShape {
            id: TabId(tab),
            title: String::new(),
            space: SpaceId::default(),
            tree: Some(SplitNode::leaf(id(pane))),
            focused: Some(id(pane)),
            pinned: false,
        };
        let empty = TabShape {
            id: TabId(3),
            title: String::new(),
            space: SpaceId::default(),
            tree: None,
            focused: None,
            pinned: false,
        };
        let arrangement = Arrangement {
            tabs: vec![shape(1, "a"), empty, shape(2, "b")],
            shown: BTreeMap::new(),
        };
        assert_eq!(
            arrangement.pane_ids(),
            [id("a"), id("b")],
            "leaves in tab order"
        );
    }
}

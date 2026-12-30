use protocol::PaneId;

use crate::ide::pane_group::PaneGroup;
use crate::identity::space_id::SpaceId;
use crate::identity::tab_id::TabId;
use crate::layout::tree::split::split_node::SplitNode;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct TabShape {
    pub(crate) id: TabId,
    pub(crate) title: String,
    pub(crate) space: SpaceId,
    pub(crate) tree: Option<SplitNode>,
    pub(crate) focused: Option<PaneId>,
    pub(crate) pinned: bool,
}

impl TabShape {
    pub(crate) fn take_over_from(
        &mut self,
        current: &[&PaneGroup],
        copies: &[PaneId],
    ) {
        let chat = self.focused_group().and_then(PaneGroup::chat).cloned();
        if let Some(tree) = self.tree.as_mut() {
            tree.take_over_from(current, copies);
        }
        let held = self.focused.as_ref();
        let still_shown = self.focused_group().and_then(PaneGroup::shown) == held;
        if !still_shown {
            let group = chat.and_then(|chat| self.tree.as_ref()?.group_of(&chat));
            self.focused = group.and_then(PaneGroup::shown).cloned();
        }
    }

    fn focused_group(&self) -> Option<&PaneGroup> {
        let focused = self.focused.as_ref()?;
        self.tree.as_ref()?.group_of(focused)
    }
}

#[cfg(test)]
mod tests {
    use crate::layout::tab::Tab;
    use crate::test_support::tab_fixtures::{id, tab_with};

    #[test]
    fn focus_moves_to_what_the_group_shows_when_its_pane_leaves() {
        let mut tab: Tab = tab_with(&["a"]);
        tab.open(crate::test_support::tab_fixtures::editor("w"), None)
            .unwrap();
        let mut shape = tab.shape();
        let mut elsewhere = tab.group_of(&id("a")).unwrap().clone();
        elsewhere.fix(&id("w"));
        elsewhere.chat = Some(id("other"));
        shape.take_over_from(&[&elsewhere], &[]);
        assert_eq!(shape.focused, Some(id("a")));
    }
}

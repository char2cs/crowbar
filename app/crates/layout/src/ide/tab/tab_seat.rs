use protocol::PaneId;

use crate::error::{Error, Result};
use crate::ide::pane_group::PaneGroup;
use crate::layout::tab::pane_instance::PaneInstance;
use crate::layout::tab::{MAX_PANES_PER_TAB, Tab};

impl Tab {
    fn check_open_in_group(
        &self,
        id: &PaneId,
        onto: (&PaneId, Option<usize>),
    ) -> Result<()> {
        if self.panes.contains_key(id) {
            return Err(Error::DuplicatePane(id.clone()));
        }
        (self.panes.len() < MAX_PANES_PER_TAB)
            .then_some(())
            .ok_or(Error::TooManyPanes {
                tab: self.id(),
                limit: MAX_PANES_PER_TAB,
            })?;
        let group = self
            .group_of(onto.0)
            .ok_or_else(|| Error::PaneNotFound(onto.0.clone()))?;
        PaneGroup::check_index(onto.1, group.len()).map(drop)
    }

    pub(crate) fn open_in_group(
        &mut self,
        instance: PaneInstance,
        onto: (&PaneId, Option<usize>),
    ) -> Result<()> {
        let id = instance.pane_id.clone();
        self.join_group(instance, onto, |group, pane| group.insert(pane, onto.1))?;
        self.focused = Some(id);
        Ok(())
    }

    pub(crate) fn surface(
        &mut self,
        pane: &PaneId,
    ) {
        let Some(group) = self.tree.as_mut().and_then(|tree| tree.group_of_mut(pane)) else {
            return;
        };
        let in_use = group.editor_open() && !group.chat_selected();
        group.active = Some(pane.clone());
        let focused = self.focused.as_ref();
        if in_use && focused.is_some_and(|focused| group.members().contains(focused)) {
            self.focused = Some(pane.clone());
        }
    }

    pub(crate) fn open_in_group_behind(
        &mut self,
        instance: PaneInstance,
        onto: &PaneId,
    ) -> Result<()> {
        self.join_group(instance, (onto, None), |group, pane| {
            group.insert_behind(pane);
            Ok(())
        })
    }

    fn join_group(
        &mut self,
        instance: PaneInstance,
        onto: (&PaneId, Option<usize>),
        seat: impl FnOnce(&mut PaneGroup, PaneId) -> Result<()>,
    ) -> Result<()> {
        let id = instance.pane_id.clone();
        self.check_open_in_group(&id, onto)?;
        let group = self
            .tree
            .as_mut()
            .and_then(|tree| tree.group_of_mut(onto.0))
            .ok_or_else(|| Error::PaneNotFound(onto.0.clone()))?;
        seat(group, id.clone())?;
        self.panes.insert(id, instance);
        Ok(())
    }

    pub(crate) fn reorder(
        &mut self,
        pane: &PaneId,
        index: usize,
    ) -> Result<()> {
        if self.is_top_level(pane) {
            return Err(Error::ChatIsNotATab(pane.clone()));
        }
        let group = self
            .tree
            .as_mut()
            .and_then(|tree| tree.group_of_mut(pane))
            .ok_or_else(|| Error::PaneNotFound(pane.clone()))?;
        group.reorder(pane, index)?;
        self.focused = Some(pane.clone());
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;
    use crate::identity::tab_id::TabId;
    use crate::layout::tree::edge::Edge;
    use crate::layout::tree::placement::Placement;

    fn id(name: &str) -> PaneId {
        PaneId::new(name).unwrap()
    }

    fn pane(name: &str) -> PaneInstance {
        PaneInstance {
            pane_id: id(name),
            type_id: PaneTypeId::new("core.terminal").unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        }
    }

    fn two_groups() -> Tab {
        let mut tab = Tab::new(TabId(1), "t", crate::identity::space_id::SpaceId::default());
        tab.open(pane("a"), None).unwrap();
        tab.open_in_group(pane("b"), (&id("a"), None)).unwrap();
        let beside = Placement {
            target: id("a"),
            edge: Edge::Right,
        };
        tab.open(pane("c"), Some(beside)).unwrap();
        tab
    }

    #[test]
    fn reordering_to_a_bad_index_is_refused_without_changes() {
        let mut tab = two_groups();
        let before = tab.clone();
        let refused = tab.reorder(&id("a"), 5);
        assert_eq!(
            refused,
            Err(Error::IndexOutOfRange { index: 5, len: 1 }),
            "index"
        );
        assert_eq!(tab, before, "unchanged");
    }
}

use protocol::PaneId;

use crate::identity::space_id::SpaceId;
use crate::layout::tab::pane_instance::PaneInstance;

#[derive(Debug, Clone, Default, PartialEq)]
pub(crate) struct Composers(Vec<(SpaceId, PaneInstance)>);

impl Composers {
    pub(crate) fn iter(&self) -> impl DoubleEndedIterator<Item = (&SpaceId, &PaneInstance)> {
        self.0.iter().map(|(space, instance)| (space, instance))
    }

    pub(crate) fn get(
        &self,
        pane: &PaneId,
    ) -> Option<&PaneInstance> {
        let mut instances = self.iter().map(|(_, instance)| instance);
        instances.find(|instance| &instance.pane_id == pane)
    }

    pub(crate) fn get_mut(
        &mut self,
        pane: &PaneId,
    ) -> Option<&mut PaneInstance> {
        let mut instances = self.0.iter_mut().map(|(_, instance)| instance);
        instances.find(|instance| &instance.pane_id == pane)
    }

    pub(crate) fn put(
        &mut self,
        space: SpaceId,
        instance: PaneInstance,
    ) {
        self.0.push((space, instance));
    }

    pub(crate) fn take(
        &mut self,
        pane: &PaneId,
    ) -> Option<(SpaceId, PaneInstance)> {
        let index = self
            .0
            .iter()
            .position(|(_, instance)| &instance.pane_id == pane)?;
        Some(self.0.remove(index))
    }

    pub(crate) fn forget(
        &mut self,
        panes: &[PaneId],
    ) {
        self.0
            .retain(|(_, instance)| !panes.contains(&instance.pane_id));
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::layout_fixtures::chat;
    use crate::test_support::tab_fixtures::id;

    #[test]
    fn only_the_named_composers_are_forgotten() {
        let mut composers = Composers::default();
        for name in ["a", "b", "c"] {
            composers.put(SpaceId::new("p1"), chat(name, name));
        }
        composers.forget(&[id("a"), id("c"), id("zz")]);
        let left: Vec<&PaneId> = composers.iter().map(|(_, held)| &held.pane_id).collect();
        assert_eq!(left, [&id("b")]);
    }
}

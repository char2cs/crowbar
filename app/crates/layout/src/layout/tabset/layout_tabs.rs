use protocol::PaneId;

use crate::error::{Error, Result};
use crate::identity::tab_id::TabId;
use crate::layout::Layout;
use crate::layout::tab::Tab;
use crate::layout::tab::pane_instance::PaneInstance;

impl Layout {
    pub(crate) fn keep_pinned_first(&mut self) {
        self.tabs.sort_by_key(|tab| !tab.pinned);
    }

    pub(crate) fn show(
        &mut self,
        id: TabId,
    ) {
        let docked = self.tab(id).filter(|_| !self.is_floating(id));
        if let Some(space) = docked.map(|tab| tab.space.clone()) {
            self.shown.insert(space, id);
        }
    }

    pub(crate) fn show_at(
        &mut self,
        index: usize,
    ) {
        if let Some(id) = self.tabs.get(index).map(Tab::id) {
            self.show(id);
        }
    }

    pub(crate) fn index_of(
        &self,
        id: TabId,
    ) -> Result<usize> {
        self.tabs
            .iter()
            .position(|tab| tab.id() == id)
            .ok_or(Error::TabNotFound(id))
    }

    pub(crate) fn index_of_pane(
        &self,
        pane: &PaneId,
    ) -> Result<usize> {
        self.tabs
            .iter()
            .position(|tab| tab.contains(pane))
            .ok_or_else(|| Error::PaneNotFound(pane.clone()))
    }

    pub(crate) fn tab_mut(
        &mut self,
        id: TabId,
    ) -> Result<&mut Tab> {
        self.tabs
            .iter_mut()
            .find(|tab| tab.id() == id)
            .ok_or(Error::TabNotFound(id))
    }

    pub(crate) fn instance_mut(
        &mut self,
        pane: &PaneId,
    ) -> Result<&mut PaneInstance> {
        if self.composers.get(pane).is_none() {
            return self.tab_of_mut(pane)?.pane_mut(pane);
        }
        let composer = self.composers.get_mut(pane);
        composer.ok_or_else(|| Error::PaneNotFound(pane.clone()))
    }

    pub(crate) fn tab_of_mut(
        &mut self,
        pane: &PaneId,
    ) -> Result<&mut Tab> {
        self.tabs
            .iter_mut()
            .find(|tab| tab.contains(pane))
            .ok_or_else(|| Error::PaneNotFound(pane.clone()))
    }

    pub(crate) fn take_tab_at(
        &mut self,
        index: usize,
    ) -> Option<Tab> {
        if index >= self.tabs.len() {
            return None;
        }
        let removed = self.tabs.remove(index);
        self.floating.remove(&removed.id());
        self.hand_over(removed.id(), &removed.space, index);
        Some(removed)
    }
}

#[cfg(test)]
mod tests {
    use crate::layout::command::Command;
    use crate::test_support::layout_fixtures::sample;

    #[test]
    fn a_floating_tab_is_never_remembered_as_shown() {
        let mut layout = sample();
        let shown = layout.shown.clone();
        let floated = layout.tabs[0].id();
        layout.apply(Command::FloatTab { tab: floated }).unwrap();
        let after = layout.shown.clone();
        layout.show(floated);
        assert_ne!(after.get(""), Some(&floated), "handed on from {shown:?}");
        assert_eq!(layout.shown, after, "not taken back");
    }
}

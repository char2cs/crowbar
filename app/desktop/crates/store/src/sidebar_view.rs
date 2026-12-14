mod declared;
mod extension_panels;
mod file_tree;
mod hosts;
mod icons;
mod panels;
mod review;
mod row_actions;
mod search;
mod space_list;

use std::sync::Arc;

use sidebar::{ActiveSpace, CurrentChat, Focus, PaneFocus, ProjectId, ProjectTree, RowId};

use crate::live::Hub;
use crate::live::SettingsSlot;
use crate::{reads, reads::space_icons};

#[derive(Debug, Clone)]
pub struct SidebarView {
    pub(crate) hub: Arc<Hub>,
    pub(crate) settings: SettingsSlot,
}

impl SidebarView {
    pub(crate) fn new(
        hub: Arc<Hub>,
        settings: SettingsSlot,
    ) -> Self {
        Self { hub, settings }
    }
}

impl ActiveSpace for SidebarView {
    fn active_project(&self) -> Option<ProjectId> {
        self.hub.read(reads::active_project)
    }

    fn tree(
        &self,
        project: &ProjectId,
    ) -> ProjectTree {
        self.hub.read(|state| reads::tree(state, project))
    }

    fn space_icon(
        &self,
        project: &ProjectId,
    ) -> sidebar::SpaceIcon {
        self.hub.read(|state| space_icons::of(state, project))
    }
}

impl CurrentChat for SidebarView {
    fn current_chat(&self) -> Option<RowId> {
        self.hub
            .read(|state| state.panels.chat.as_deref().map(RowId::from))
    }
}

impl PaneFocus for SidebarView {
    fn focus(&self) -> Focus {
        self.hub.read(reads::focus)
    }

    fn running_agents(&self) -> Vec<sidebar::RunningAgent> {
        self.hub.read(crate::plan::running)
    }

    fn can_start_terminal_thread(&self) -> bool {
        self.hub
            .read(|state| reads::shown(state).is_some_and(|slot| slot.terminal_threads))
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{
        Changes, ChangesSource as _, FileTreeViewSource as _, FilesSource as _, HostId,
        HostSpaces as _, ScopeSync, SpaceList as _,
    };

    use super::*;
    use crate::test_support::state;

    #[test]
    fn the_view_answers_from_the_shared_state() {
        let (state, _) = state();
        let view = SidebarView::new(Hub::new(state, Arc::new(|| {})), SettingsSlot::default());
        assert_eq!(view.sync_on(&HostId::from("local")), ScopeSync::Ready);
        assert_eq!(view.projects().len(), 1);
        assert!(!view.can_start_terminal_thread());
        assert_eq!(view.files().len(), 0);
        assert_eq!(view.changes(), Changes::default());
        assert_eq!(view.file_tree_view(), sidebar::FileTreeView::default());
    }

    #[test]
    fn the_current_chat_is_the_one_the_panels_follow() {
        let (state, _) = state();
        let view = SidebarView::new(Hub::new(state, Arc::new(|| {})), SettingsSlot::default());
        for chat in [None, Some("t"), Some("hc"), None] {
            view.hub
                .edit_view(|state| state.panels.follow(chat.map(str::to_owned)));
            assert_eq!(view.current_chat(), chat.map(RowId::from), "{chat:?}");
        }
    }
}

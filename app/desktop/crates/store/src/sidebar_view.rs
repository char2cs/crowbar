mod file_tree;
mod hosts;
mod icons;
mod panels;
mod search;
mod space_list;

use std::sync::Arc;

use sidebar::{
    ActiveSpace, CurrentChat, Focus, MoveTarget, PaneFocus, ProjectId, ProjectTree, RowActions,
    RowId,
};

use crate::live::Follower;
use crate::live::Hub;
use crate::live::SettingsSlot;
use crate::{
    reads,
    reads::{files as files_reads, space_icons},
};

#[derive(Debug, Clone)]
pub struct SidebarView {
    pub(crate) hub: Arc<Hub>,
    pub(crate) settings: SettingsSlot,
    pub(crate) follower: Follower,
}

impl SidebarView {
    pub(crate) fn new(
        hub: Arc<Hub>,
        (settings, follower): (SettingsSlot, Follower),
    ) -> Self {
        Self {
            hub,
            settings,
            follower,
        }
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
            .read(|state| state.panels.chat_of(self.follower).map(RowId::from))
    }
}

impl PaneFocus for SidebarView {
    fn focus(&self) -> Focus {
        self.hub.read(|state| reads::focus(state, self.follower))
    }

    fn running_agents(&self) -> Vec<sidebar::RunningAgent> {
        self.hub.read(crate::plan::running)
    }

    fn can_start_terminal_thread(&self) -> bool {
        self.hub
            .read(|state| reads::shown(state).is_some_and(|slot| slot.terminal_threads))
    }
}

impl RowActions for SidebarView {
    fn move_targets(
        &self,
        row: &RowId,
    ) -> Vec<MoveTarget> {
        self.hub.read(|state| reads::move_targets(state, row))
    }

    fn serves(
        &self,
        command: &sidebar::Command,
    ) -> bool {
        files_reads::shown(command)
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

    fn main_view(hub: Arc<Hub>) -> SidebarView {
        SidebarView::new(hub, (SettingsSlot::default(), Follower::MAIN))
    }

    #[test]
    fn the_view_answers_from_the_shared_state() {
        let (state, _) = state();
        let view = main_view(Hub::new(state, Arc::new(|| {})));
        assert_eq!(view.sync_on(&HostId::from("local")), ScopeSync::Ready);
        assert_eq!(view.projects().len(), 1);
        assert!(!view.can_start_terminal_thread());
        assert_eq!(view.files().len(), 0);
        assert_eq!(view.changes(), Changes::default());
        assert_eq!(view.file_tree_view(), sidebar::FileTreeView::default());
    }

    #[test]
    fn the_current_chat_is_the_one_its_follower_follows() {
        let (mut state, _) = state();
        let window = state.panels.add();
        let hub = Hub::new(state, Arc::new(|| {}));
        let view = main_view(Arc::clone(&hub));
        let pip = SidebarView::new(hub, (SettingsSlot::default(), window));
        pip.hub
            .edit_view(|state| state.panels.follow(window, Some("hc".into())));
        for chat in [None, Some("t"), Some("hc"), None] {
            view.hub
                .edit_view(|state| state.panels.follow(Follower::MAIN, chat.map(str::to_owned)));
            assert_eq!(view.current_chat(), chat.map(RowId::from), "{chat:?}");
            assert_eq!(pip.current_chat(), Some(RowId::from("hc")), "{chat:?}");
        }
        assert_eq!(pip.focus(), Focus::Workspace);
    }
}

mod file_tree;
mod hosts;
mod icons;
mod panels;
mod search;
mod space_list;

use std::sync::Arc;

use sidebar::{
    ActiveSpace, CurrentChat, ExtensionPanels, Focus, FolderIcons, MoveTarget, PaneFocus,
    PanelContext, PanelEntry, ProjectId, ProjectTree, RowActions, RowId, SpaceActions,
};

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

impl SpaceActions for SidebarView {
    fn space_actions(
        &self,
        project: &ProjectId,
    ) -> Vec<slotview::SpaceAction> {
        self.hub.read(|state| {
            reads::host_of(state, project.as_str())
                .map_or_else(Vec::new, |slot| slot.extensions.space_items())
        })
    }
}

impl FolderIcons for SidebarView {
    fn folder_icon(
        &self,
        project: &ProjectId,
        owner: &str,
    ) -> Option<sidebar::FolderIcon> {
        self.hub.read(|state| {
            reads::host_of(state, project.as_str())
                .and_then(|slot| slot.extensions.folder_icon(owner))
        })
    }
}

impl ExtensionPanels for SidebarView {
    fn extension_panels(&self) -> Vec<PanelEntry> {
        self.hub.read(reads::panels)
    }

    fn panel_context(&self) -> PanelContext {
        self.hub.read(reads::panel_context)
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

    fn declaring_git() -> (crate::live::State, Arc<crate::extensions::HostExtensions>) {
        let client = daemonapi::Client::new(
            crate::test_support::git_daemon(),
            crate::test_support::local(),
        );
        let spec = crate::live::HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: None,
        };
        let slot = crate::test_support::slot_on(spec, client);
        let extensions = Arc::clone(&slot.extensions);
        let mut state = crate::live::State::new(vec![slot]);
        for frame in crate::test_support::frames() {
            state.apply("local", frame);
        }
        (state, extensions)
    }

    fn viewing(state: crate::live::State) -> SidebarView {
        SidebarView::new(Hub::new(state, Arc::new(|| {})), SettingsSlot::default())
    }

    #[tokio::test]
    async fn a_declared_space_action_is_offered_and_an_undeclared_one_is_not() {
        let (state, extensions) = declaring_git();
        let view = viewing(state);
        let project = view.active_project().unwrap();
        assert_eq!(view.space_actions(&project), []);
        extensions.connect().await.unwrap();
        let offered = view.space_actions(&project);
        let ids: Vec<&str> = offered.iter().map(|item| item.action.id.as_str()).collect();
        assert_eq!(ids, ["git.add-repo"]);
        assert_eq!(
            offered.first().and_then(|item| item.directory_prompt()),
            Some(("Add repository", "Add"))
        );
        assert_eq!(view.space_actions(&ProjectId::from("nowhere")), []);
    }

    #[tokio::test]
    async fn the_owners_icon_action_and_sources_are_offered_once_it_is_connected_and_enabled() {
        let (state, extensions) = declaring_git();
        let view = viewing(state);
        let project = view.active_project().unwrap();
        assert_eq!(view.folder_icon(&project, "git"), None);
        extensions.connect().await.unwrap();
        let icon = view.folder_icon(&project, "git").unwrap();
        assert_eq!(icon.action, "git.change-icon");
        assert_eq!(icon.sources.len(), 1);
        assert_eq!(view.folder_icon(&project, "other"), None);
        assert_eq!(view.folder_icon(&ProjectId::from("nowhere"), "git"), None);
    }
}

mod file_tree;
mod hosts;
mod icons;
mod panels;
mod search;
mod space_list;

use std::sync::Arc;

use protocol::HostId;
use sidebar::{
    ActiveSpace, CurrentChat, Focus, MoveTarget, PaneFocus, ProjectId, ProjectTree, RowActions,
    RowId, SpaceActions,
};

use crate::extensions::HostExtensionSet;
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
    pub(crate) extensions: Arc<HostExtensionSet>,
}

impl SidebarView {
    pub(crate) fn new(
        hub: Arc<Hub>,
        settings: SettingsSlot,
        extensions: Arc<HostExtensionSet>,
    ) -> Self {
        Self {
            hub,
            settings,
            extensions,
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
        let host = self.hub.read(|state| {
            reads::host_of(state, project.as_str()).and_then(|slot| HostId::new(&slot.spec.id).ok())
        });
        let Some(host) = host else {
            return Vec::new();
        };
        self.extensions.space_items(&host)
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
        let view = SidebarView::new(
            Hub::new(state, Arc::new(|| {})),
            SettingsSlot::default(),
            crate::test_support::extensions(),
        );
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
        let view = SidebarView::new(
            Hub::new(state, Arc::new(|| {})),
            SettingsSlot::default(),
            crate::test_support::extensions(),
        );
        for chat in [None, Some("t"), Some("hc"), None] {
            view.hub
                .edit_view(|state| state.panels.follow(chat.map(str::to_owned)));
            assert_eq!(view.current_chat(), chat.map(RowId::from), "{chat:?}");
        }
    }

    fn viewing(
        state: crate::live::State,
        set: &Arc<HostExtensionSet>,
    ) -> SidebarView {
        let hub = Hub::new(state, Arc::new(|| {}));
        SidebarView::new(hub, SettingsSlot::default(), Arc::clone(set))
    }

    fn git_daemon() -> Arc<crate::test_support::FakeDaemon> {
        let daemon = crate::test_support::FakeDaemon::shared();
        daemon.ok(
            "GET",
            "/v1/extensions/contributions",
            r#"{"extensions":[{"id":"git","name":"Git","actions":[
                {"id":"git.add-repo","surface":"space","placement":"menu","on":"always",
                 "label":"Import a Repo…","order":"before:new-folder",
                 "input":{"directory":{"title":"Add repository","submit":"Add"}}}]}]}"#,
        );
        daemon.ok(
            "GET",
            "/v1/extensions",
            r#"{"extensions":[{"id":"git","desired":"enabled","state":"running","version":"1"}],
                "safeMode":{"active":false,"blamed":[]}}"#,
        );
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        daemon
    }

    #[tokio::test]
    async fn a_declared_space_action_is_offered_and_an_undeclared_one_is_not() {
        let (state, _) = state();
        let set = Arc::new(HostExtensionSet::new(git_daemon()));
        let view = viewing(state, &set);
        let project = view.active_project().unwrap();
        assert_eq!(view.space_actions(&project), []);
        set.on(&protocol::HostId::new("local").unwrap())
            .connect()
            .await
            .unwrap();
        let offered = view.space_actions(&project);
        let ids: Vec<&str> = offered.iter().map(|item| item.action.id.as_str()).collect();
        assert_eq!(ids, ["git.add-repo"]);
        assert_eq!(
            offered.first().and_then(|item| item.directory_prompt()),
            Some(("Add repository", "Add"))
        );
        assert_eq!(view.space_actions(&ProjectId::from("nowhere")), []);
    }
}

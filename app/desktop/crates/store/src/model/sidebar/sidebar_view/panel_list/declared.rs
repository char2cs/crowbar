use sidebar::{FolderIcons, ProjectId, SpaceActions};

use crate::model::sidebar::reads;
use crate::model::sidebar::sidebar_view::SidebarView;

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

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use sidebar::ActiveSpace as _;

    use super::*;
    use crate::model::live::{Hub, SettingsSlot};

    fn declaring_git() -> (
        crate::model::live::State,
        Arc<crate::extensions::HostExtensions>,
    ) {
        let client = daemonapi::Client::new(
            crate::test_support::git_daemon(),
            crate::test_support::local(),
        );
        let spec = crate::model::live::HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: None,
        };
        let slot = crate::test_support::slot_on(spec, client);
        let extensions = Arc::clone(&slot.extensions);
        let mut state = crate::model::live::State::new(vec![slot]);
        for frame in crate::test_support::frames() {
            state.apply("local", frame);
        }
        (state, extensions)
    }

    fn viewing(state: crate::model::live::State) -> SidebarView {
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

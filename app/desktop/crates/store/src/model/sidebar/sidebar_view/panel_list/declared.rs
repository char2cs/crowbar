use sidebar::{FolderIcons, ProjectId, SpaceActions};

use crate::model::live::State;
use crate::model::sidebar::reads;
use crate::model::sidebar::rows::appearance::decor::Decor;
use crate::model::sidebar::sidebar_view::SidebarView;

impl SpaceActions for SidebarView {
    fn space_actions(
        &self,
        project: &ProjectId,
    ) -> Vec<slotview::SpaceAction> {
        self.hub.read(|state| items_of(state, project))
    }

    fn space_action_states(
        &self,
        project: &ProjectId,
    ) -> Vec<(String, slotview::ActionState)> {
        self.hub.read(|state| states_of(state, project))
    }
}

fn items_of(
    state: &State,
    project: &ProjectId,
) -> Vec<slotview::SpaceAction> {
    let slot = reads::host_of(state, project.as_str());
    slot.map_or_else(Vec::new, |slot| slot.extensions.space_items())
}

fn states_of(
    state: &State,
    project: &ProjectId,
) -> Vec<(String, slotview::ActionState)> {
    let slot = reads::host_of(state, project.as_str());
    slot.map_or_else(Vec::new, |slot| {
        Decor::of(slot, project.as_str(), &state.icons).space_states()
    })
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
    use crate::model::live::Follower;
    use std::sync::Arc;

    use sidebar::ActiveSpace as _;

    use super::*;
    use crate::model::live::{Hub, SettingsSlot};

    fn declaring_git() -> (State, Arc<crate::extensions::HostExtensions>) {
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
        let mut state = State::new(vec![slot]);
        for frame in crate::test_support::frames() {
            state.apply("local", frame);
        }
        (state, extensions)
    }

    fn viewing(state: State) -> SidebarView {
        SidebarView::new(
            Hub::new(state, Arc::new(|| {})),
            (SettingsSlot::default(), Follower::MAIN),
        )
    }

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

    fn pushing(state: &mut State) {
        let item = serde_json::json!({"kind": "actions",
            "data": [{"id": "git.add-repo", "enabled": false}]});
        let entry = serde_json::json!({"owner": "git", "targetKind": "space",
            "targetId": "p", "surface": "space.actions", "items": [item]});
        let pushed = serde_json::json!({"revision": 1, "entries": [entry]});
        let slots = &state.hosts[0].slots;
        slots.open_space("p");
        slots.load("p", serde_json::from_value(pushed).unwrap());
    }

    async fn a_pushed_space_menu_state_is_read_with_the_extension_that_pushed_it() {
        let (mut state, extensions) = declaring_git();
        extensions.connect().await.unwrap();
        pushing(&mut state);
        let view = viewing(state);
        let read = view.space_action_states(&ProjectId::from("p"));
        let read: Vec<(&str, &str, bool)> = read
            .iter()
            .map(|(owner, held)| (owner.as_str(), held.id.as_str(), held.enabled))
            .collect();
        assert_eq!(read, [("git", "git.add-repo", false)]);
        assert_eq!(view.space_action_states(&ProjectId::from("nowhere")), []);
    }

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

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 3] = [
        || Box::pin(a_declared_space_action_is_offered_and_an_undeclared_one_is_not()),
        || Box::pin(a_pushed_space_menu_state_is_read_with_the_extension_that_pushed_it()),
        || {
            Box::pin(
                the_owners_icon_action_and_sources_are_offered_once_it_is_connected_and_enabled(),
            )
        },
    ];

    async fn run_all() {
        for case in CASES {
            case().await;
        }
    }

    #[tokio::test]
    async fn what_extensions_declare_and_push_for_a_space_is_read() {
        run_all().await;
    }
}

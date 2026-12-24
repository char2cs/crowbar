use sidebar::{ExtensionPanel, PanelContext, PanelEntry};

use crate::extensions::SidebarPanelView;
use crate::model::live::Follower;
use crate::model::live::State;
use crate::model::live::thread_folder::owned_folder;
use crate::model::sidebar::reads::file::files;
use crate::model::sidebar::reads::shown;

pub(crate) fn panels(
    state: &State,
    follower: Follower,
) -> Vec<PanelEntry> {
    let Some(slot) = files::host_of_followed(state, follower).or_else(|| shown(state)) else {
        return Vec::new();
    };
    let listed = SidebarPanelView::listed(&slot.extensions.rows(), &slot.extensions.entries());
    listed
        .into_iter()
        .map(|view| {
            PanelEntry::new(
                ExtensionPanel::new(view.extension, view.id),
                view.title,
                view.icon,
                view.entry,
            )
        })
        .collect()
}

pub(crate) fn panel_context(
    state: &State,
    follower: Follower,
) -> PanelContext {
    PanelContext {
        thread_id: state.panels.chat_of(follower).map(str::to_owned),
        folder_id: followed_folder(state, follower),
    }
}

fn followed_folder(
    state: &State,
    follower: Follower,
) -> Option<String> {
    let store = &files::host_of_followed(state, follower)?.store;
    owned_folder(store, files::followed_thread(state, follower)).map(|folder| folder.id.clone())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    fn titles(state: &State) -> Vec<String> {
        assert_eq!(
            panel_context(state, Follower::MAIN),
            PanelContext::default()
        );
        panels(state, Follower::MAIN)
            .into_iter()
            .map(|entry| entry.title)
            .collect()
    }

    #[tokio::test]
    async fn the_shown_host_lists_its_panels_before_any_thread_is_open() {
        let (with_git, extensions) = crate::test_support::git_owned_state();
        extensions.connect().await.unwrap();
        assert_eq!(titles(&with_git), ["Changes"]);
        assert_eq!(titles(&state().0), [""; 0]);
    }

    #[test]
    fn the_context_is_the_followed_thread_and_its_owned_folder() {
        let (mut state, _) = state();
        let window = state.panels.add();
        state.panels.follow(Follower::MAIN, Some("bo".into()));
        state.panels.follow(window, Some("rdo".into()));
        let found = [Follower::MAIN, window].map(|follower| {
            let context = panel_context(&state, follower);
            (context.thread_id, context.folder_id)
        });
        let held = |thread: &str, folder: &str| (Some(thread.into()), Some(folder.into()));
        assert_eq!(found, [held("bo", "b"), held("rdo", "r")], "each its own");
    }
}

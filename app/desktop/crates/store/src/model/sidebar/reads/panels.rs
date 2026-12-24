use sidebar::{ExtensionPanel, PanelContext, PanelEntry};

use crate::extensions::SidebarPanelView;
use crate::model::live::State;
use crate::model::live::thread_folder::owned_folder;
use crate::model::sidebar::reads::file::files;
use crate::model::sidebar::reads::shown;

pub(crate) fn panels(state: &State) -> Vec<PanelEntry> {
    let Some(slot) = files::host_of_followed(state).or_else(|| shown(state)) else {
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

pub(crate) fn panel_context(state: &State) -> PanelContext {
    PanelContext {
        thread_id: state.panels.chat.clone(),
        folder_id: followed_folder(state),
    }
}

fn followed_folder(state: &State) -> Option<String> {
    let store = &files::host_of_followed(state)?.store;
    owned_folder(store, files::followed_thread(state)).map(|folder| folder.id.clone())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    fn titles(state: &State) -> Vec<String> {
        assert_eq!(panel_context(state), PanelContext::default());
        panels(state).into_iter().map(|entry| entry.title).collect()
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
        state.panels.follow(Some("bo".into()));
        let context = panel_context(&state);
        assert_eq!(context.thread_id.as_deref(), Some("bo"));
        assert_eq!(context.folder_id.as_deref(), Some("b"));
    }
}

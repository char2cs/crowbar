use sidebar::{ExtensionPanel, PanelContext, PanelEntry};

use crate::extensions::SidebarPanelView;
use crate::model::live::State;
use crate::model::live::thread_folder::owned_folder;
use crate::model::sidebar::reads::file::files;

pub(crate) fn panels(state: &State) -> Vec<PanelEntry> {
    let Some(slot) = files::host_of_followed(state) else {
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

    #[test]
    fn nothing_followed_means_no_ids_and_no_extension_means_no_panel() {
        let (state, _) = state();
        assert_eq!(panel_context(&state), PanelContext::default());
        assert_eq!(panels(&state), []);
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

use sidebar::{ExtensionPanel, PanelContext, PanelEntry};

use crate::extensions::SidebarPanelView;
use crate::live::{HostSlot, State};
use crate::reads::files;

fn host_of_panels(state: &State) -> Option<&HostSlot> {
    files::host_of_followed(state).or_else(|| state.hosts.first())
}

pub(crate) fn panels(state: &State) -> Vec<PanelEntry> {
    let Some(slot) = host_of_panels(state) else {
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
        folder_id: files::followed_workspace(state).map(|workspace| workspace.id.clone()),
    }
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
    fn the_context_is_the_followed_chat_and_its_workspace() {
        let (mut state, _) = state();
        state.panels.follow(Some("hc".into()));
        let context = panel_context(&state);
        assert_eq!(context.thread_id.as_deref(), Some("hc"));
        assert_eq!(context.folder_id.as_deref(), Some("hw"));
    }
}

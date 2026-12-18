use sidebar::{ExtensionPanels, PanelContext, PanelEntry};

use crate::model::sidebar::reads;
use crate::model::sidebar::sidebar_view::SidebarView;

impl ExtensionPanels for SidebarView {
    fn extension_panels(&self) -> Vec<PanelEntry> {
        self.hub.read(reads::panels)
    }

    fn panel_context(&self) -> PanelContext {
        self.hub.read(reads::panel_context)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use sidebar::ExtensionPanels as _;

    use crate::model::live::{Hub, SettingsSlot};
    use crate::model::sidebar::sidebar_view::SidebarView;
    use crate::test_support::state;

    #[test]
    fn a_view_without_extension_panels_lists_none_and_names_no_thread_or_folder() {
        let (state, _) = state();
        let view = SidebarView::new(Hub::new(state, Arc::new(|| {})), SettingsSlot::default());
        assert_eq!(view.extension_panels(), []);
        assert_eq!(view.panel_context(), sidebar::PanelContext::default());
    }
}

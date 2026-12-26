pub(super) mod panel_context;
pub(super) mod panel_entry;

use crate::session::switcher::extension_panels::panel_context::PanelContext;
use crate::session::switcher::extension_panels::panel_entry::PanelEntry;

pub trait ExtensionPanels {
    fn extension_panels(&self) -> Vec<PanelEntry> {
        Vec::new()
    }

    fn panel_context(&self) -> PanelContext {
        PanelContext::default()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;
    use crate::view::ExtensionPanel;

    #[test]
    fn a_shell_without_extensions_lists_no_panel_and_no_context() {
        let data = DemoShell::reference();
        assert_eq!(data.extension_panels().len(), 0);
        assert_eq!(data.panel_context(), PanelContext::default());
    }

    #[test]
    fn the_demo_lists_the_panels_it_was_given_with_the_context_it_follows() {
        let panel = ExtensionPanel::new("git", "changes");
        let context = PanelContext {
            thread_id: Some("t1".into()),
            folder_id: Some("f1".into()),
        };
        let data = DemoShell::reference()
            .with_panels(vec![PanelEntry::new(
                panel.clone(),
                "Changes",
                "git-branch",
                "ui/changes.html",
            )])
            .with_panel_context(context.clone());
        assert_eq!(data.extension_panels()[0].panel, panel);
        assert_eq!(data.panel_context(), context);
    }
}

use crate::panes::strip::tracking::dirty::dirty_panes::DirtyPanes;
use crate::panes::strip::tracking::dirty::titles::Titles;
use crate::panes::surface::browser::browser_ids::BrowserIds;
use crate::panes::surface::kinds::core::serials::Serials;
use crate::panes::surface::terminals::session::terminal_ids::TerminalIds;
use crate::shell::shell_state::ShellState;
use layout::{Layout, Tab};
use panehost::PaneHost;

impl ShellState {
    pub(crate) fn layout(&self) -> &Layout {
        self.history.layout()
    }

    pub(crate) fn layout_revision(&self) -> u64 {
        self.layout_revision
    }

    pub(crate) fn space(&self) -> String {
        self.space.active()
    }

    pub(crate) fn showing(&self) -> Option<&Tab> {
        self.history.layout().showing(&self.space.active())
    }

    pub(crate) fn titles(&self) -> Titles {
        self.titles.clone()
    }

    pub(crate) fn dirty(&self) -> DirtyPanes {
        self.dirty.clone()
    }

    pub(crate) fn browsers(&self) -> BrowserIds {
        self.browsers.clone()
    }

    pub(crate) fn terminals(&self) -> TerminalIds {
        self.terminals.clone()
    }

    pub(crate) fn serials(&self) -> Serials {
        self.serials.clone()
    }

    pub(crate) fn host(&self) -> &PaneHost {
        &self.host
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, PaneTitle};

    use crate::system::test_support::shell_rig;

    #[test]
    fn every_handle_to_the_titles_sees_the_same_titles() {
        let rig = shell_rig();
        let pane = PaneId::new("p1").unwrap();
        rig.shell
            .titles()
            .set(pane.clone(), PaneTitle::new("Fix").unwrap());
        let seen = rig.shell.titles().get(&pane).map(|title| title.to_string());
        assert_eq!(seen.as_deref(), Some("Fix"));
    }
}

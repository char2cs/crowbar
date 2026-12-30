use editorview::idle_editors;
use layout::Layout;
use panehost::{Serials, Titles};
use terminalview::{TerminalIds, idle_terminals};

use crate::panes::surface::browser::browser_bars::BrowserBars;
use crate::panes::surface::browser::browser_ids::BrowserIds;
use crate::panes::surface::content::source::ide_menu::ide_menu_panes::IdeMenuPanes;
use crate::panes::surface::content::source::native_panes::NativePanes;
use crate::panes::surface::content::source::shell_pane_source::ShellPaneSource;
use crate::system::test_support::idle_settings;

pub(crate) fn idle_source() -> ShellPaneSource {
    let bars = BrowserBars::new(BrowserIds::default(), async_channel::unbounded().0);
    let native = NativePanes::new(
        idle_terminals(TerminalIds::default()).unwrap(),
        IdeMenuPanes::new(async_channel::unbounded().0),
        idle_editors(),
        idle_settings(),
    );
    let serials = Serials::above(&Layout::default());
    ShellPaneSource::new(Titles::default(), serials, bars, native)
}

#[cfg(test)]
mod tests {
    use layoutview::PaneContent as _;
    use protocol::PaneId;

    use super::*;

    #[test]
    fn an_idle_source_draws_nothing_native() {
        let pane = PaneId::new("p1").unwrap();
        assert!(!idle_source().is_native(&pane));
    }
}

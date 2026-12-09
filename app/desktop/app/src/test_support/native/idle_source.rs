use layout::Layout;

use crate::panes::browser::browser_bars::BrowserBars;
use crate::panes::browser::browser_ids::BrowserIds;
use crate::panes::content::ide_menu::ide_menu_panes::IdeMenuPanes;
use crate::panes::content::native_panes::NativePanes;
use crate::panes::content::shell_pane_source::ShellPaneSource;
use crate::panes::kinds::serials::Serials;
use crate::panes::terminals::terminal_ids::TerminalIds;
use crate::panes::tracking::titles::Titles;
use crate::test_support::{idle_editors, idle_settings, idle_terminals};

pub(crate) fn idle_source() -> ShellPaneSource {
    let bars = BrowserBars::new(BrowserIds::default(), async_channel::unbounded().0);
    let native = NativePanes::new(
        idle_terminals(TerminalIds::default()),
        IdeMenuPanes::new(async_channel::unbounded().0),
        idle_editors(),
        idle_settings(),
    );
    let serials = Serials::above(&Layout::default());
    ShellPaneSource::new(Titles::default(), serials, bars, native)
}

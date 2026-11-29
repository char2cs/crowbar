use std::rc::Rc;

use gpui::{AnyView, App, Entity, Window};
use protocol::PaneId;
use viewtabs::TabBar;

use super::ShellPaneSource;

pub(crate) type JoinedCorners = Rc<dyn Fn(&App) -> (f32, f32)>;

impl ShellPaneSource {
    pub(crate) fn following_strip(
        mut self,
        tabs: &Entity<TabBar>,
    ) -> Self {
        let bar = tabs.downgrade();
        self.joined = Rc::new(move |cx| {
            bar.upgrade()
                .map_or((0.0, 0.0), |bar| bar.read(cx).edge_merge(cx))
        });
        self
    }
}

impl layoutview::PaneChrome for ShellPaneSource {
    fn joined_corners(
        &self,
        cx: &App,
    ) -> (f32, f32) {
        (self.joined)(cx)
    }

    fn chrome_height(
        &self,
        pane: &PaneId,
    ) -> f32 {
        self.bars.height(pane)
    }

    fn chrome(
        &self,
        pane: &PaneId,
        _window: &mut Window,
        cx: &mut App,
    ) -> Option<AnyView> {
        self.bars.view(pane, cx)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, TestAppContext};
    use layoutview::PaneChrome as _;

    use super::*;
    use crate::panes::browser::browser_bars::BrowserBars;
    use crate::panes::browser::browser_ids::BrowserIds;
    use crate::panes::content::ide_menu::ide_menu_panes::IdeMenuPanes;
    use crate::panes::content::native_panes::NativePanes;
    use crate::panes::kinds::serials::Serials;
    use crate::panes::terminals::terminal_ids::TerminalIds;
    use crate::panes::tracking::titles::Titles;
    use crate::test_support::idle_terminals;

    fn source() -> ShellPaneSource {
        let bars = BrowserBars::new(BrowserIds::default(), async_channel::unbounded().0);
        let native = NativePanes::new(
            idle_terminals(TerminalIds::default()),
            IdeMenuPanes::new(async_channel::unbounded().0),
            crate::test_support::idle_editors(),
            crate::test_support::idle_settings(),
        );
        let serials = Serials::above(&layout::Layout::default());
        ShellPaneSource::new(Titles::default(), serials, bars, native)
    }

    #[gpui::test]
    fn the_corners_come_from_the_strip_it_follows_and_from_nothing_without_one(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let alone = source();
        let tabs = cx.new(|_| TabBar::new(layout::TabId(1)));
        let following = source().following_strip(&tabs);
        cx.update(|cx| {
            assert_eq!(alone.joined_corners(cx), (0.0, 0.0), "no strip");
            assert_eq!(following.joined_corners(cx), (0.0, 0.0), "no tabs");
        });
    }
}

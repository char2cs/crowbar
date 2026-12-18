use std::rc::Rc;

use gpui::{AnyView, App, Entity, Window};
use protocol::PaneId;
use viewtabs::TabBar;

use crate::panes::surface::content::source::shell_pane_source::ShellPaneSource;

pub(super) type JoinedCorners = Rc<dyn Fn(&App) -> (f32, f32)>;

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
    use gpui::TestAppContext;
    use layout::TabId;
    use layoutview::PaneChrome as _;
    use protocol::PaneId;
    use viewtabs::{MemberFocus, MemberKind, MemberView, TabView};

    use super::*;
    use crate::panes::strip::tracking::dirty::titles::Titles;
    use crate::panes::surface::browser::browser_bars::BrowserBars;
    use crate::panes::surface::browser::browser_ids::BrowserIds;
    use crate::panes::surface::content::source::ide_menu::ide_menu_panes::IdeMenuPanes;
    use crate::panes::surface::content::source::native_panes::NativePanes;
    use crate::panes::surface::kinds::core::serials::Serials;
    use crate::panes::surface::terminals::session::terminal_ids::TerminalIds;
    use crate::system::test_support::idle_terminals;

    fn source() -> ShellPaneSource {
        let bars = BrowserBars::new(BrowserIds::default(), async_channel::unbounded().0);
        let native = NativePanes::new(
            idle_terminals(TerminalIds::default()),
            IdeMenuPanes::new(async_channel::unbounded().0),
            crate::system::test_support::idle_editors(),
            crate::system::test_support::idle_settings(),
        );
        let serials = Serials::above(&layout::Layout::default());
        ShellPaneSource::new(Titles::default(), serials, bars, native)
    }

    fn flush_strip(cx: &mut TestAppContext) -> Entity<TabBar> {
        cx.update(|cx| {
            ui::init(cx).expect("ui installs");
            cx.set_global(ui::Theme::default());
            cx.set_global(ui::Motion::reduced());
        });
        let (tabs, cx) = cx.add_window_view(|_, _| TabBar::new(|| TabId(2)));
        let member = MemberView {
            pane: PaneId::new("a").expect("id"),
            label: "a".into(),
            provisional: false,
            working: false,
            kind: MemberKind::Chat,
            mark: None,
            focus: MemberFocus::Focused,
        };
        let only = TabView {
            pinned: false,
            id: TabId(1),
            members: vec![member],
        };
        tabs.update(cx, |bar, cx| bar.set_tabs(vec![only], Some(TabId(1)), cx));
        cx.run_until_parked();
        tabs
    }

    #[gpui::test]
    fn the_corners_come_from_the_strip_it_follows_and_from_nothing_without_one(
        cx: &mut TestAppContext
    ) {
        let tabs = flush_strip(cx);
        let alone = source();
        let following = source().following_strip(&tabs);
        cx.update(|cx| {
            assert_eq!(alone.joined_corners(cx), (0.0, 0.0), "no strip");
            assert_eq!(following.joined_corners(cx), (1.0, 0.0), "flush");
        });
    }
}

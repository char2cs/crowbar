use gpui::App;
use panehost::{ExtensionView, PaneDisplay, PaneHost};
use protocol::{ExtensionId, HostId, PaneId, WishAnchor};
use sheet::Frame;
use stage::Page;
use webview::{CardSide, Handle, Touches};

use crate::workspace::Workspace;
use crate::workspace::pane::page::pages::Cover;
use crate::workspace::part::trouble::Trouble as _;

const TO_THE_TOP: &str = include_str!("to_the_top.js");

impl Workspace {
    pub fn darken(
        &mut self,
        page: Page,
        shade: f32,
    ) {
        self.pages.cover_on(page).0 = shade;
        self.cover_again();
    }

    pub fn set_touches(
        &mut self,
        page: Page,
        touches: Touches,
    ) {
        self.pages.cover_on(page).1 = touches;
        self.cover_again();
    }

    pub fn lie_under_a_card(
        &mut self,
        page: Page,
        side: Option<CardSide>,
    ) {
        self.pages.cover_on(page).2 = side;
        self.cover_again();
    }

    pub(super) fn cover_again(&self) {
        for (page, over) in &self.pages.covers {
            self.on_page(*page, |handle| cover(handle, *over));
        }
    }

    pub fn scroll_to_top(
        &self,
        page: Page,
        cx: &mut App,
    ) {
        let Some(pane) = self.pane_on(page) else {
            return;
        };
        self.editors.scroll_to_top(&pane, cx);
        self.terminals.scroll_to_top(&pane, cx);
        self.on_page(page, |handle| handle.eval(TO_THE_TOP));
    }

    #[must_use]
    pub fn is_loading(
        &self,
        page: Page,
    ) -> bool {
        let host = &self.pages.host;
        let pane = self.pane_on(page);
        pane.is_some_and(|pane| host.display(&pane) == PaneDisplay::Web && !host.is_mounted(&pane))
    }

    #[must_use]
    pub fn frame_in(
        &self,
        pane: &PaneId,
        within: WishAnchor,
    ) -> Frame {
        let is_panel = self.pages.host.is_panel(pane);
        let is_dialog = self.dialog().as_ref() == Some(pane);
        let page = match self.chat() {
            _ if is_dialog => None,
            Some(chat) if chat == *pane => Some(Page::Thread),
            _ if is_panel => Some(Page::Files),
            _ => Some(Page::Code),
        };
        self.pages.frame_in(page, within)
    }

    pub fn tell_pages(
        &mut self,
        tell: impl FnOnce(&mut PaneHost) -> panehost::Result<()>,
    ) {
        tell(&mut self.pages.host).or_tell("telling the pages something");
    }

    pub fn take_extensions_from(
        &mut self,
        host: HostId,
    ) {
        self.pages.host.take_extensions_from(host);
    }

    #[must_use]
    pub fn declared_view(
        &self,
        extension: &ExtensionId,
        view: &str,
    ) -> Option<ExtensionView> {
        self.pages.host.extension_view(extension, view)
    }

    pub(super) fn on_page(
        &self,
        page: Page,
        change: impl FnOnce(&Handle) -> webview::Result<()>,
    ) {
        let pane = self.pane_on(page);
        let handle = pane.and_then(|pane| self.pages.host.handle(&pane).ok());
        if let Some(handle) = handle {
            change(handle).or_tell("moving a page");
        }
    }

    pub(super) fn pane_on(
        &self,
        page: Page,
    ) -> Option<PaneId> {
        match page {
            Page::Thread => self.chat(),
            Page::Code => self.shown_pane(),
            Page::Files => self.pages.host.panel_ids().next().cloned(),
            Page::Threads => None,
        }
    }
}

fn cover(
    handle: &Handle,
    (shade, touches, side): Cover,
) -> webview::Result<()> {
    handle.darken(shade)?;
    handle.lie_under_a_card(side)?;
    handle.set_touches(touches)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::screen::Screen;

    const ANCHOR: WishAnchor = WishAnchor {
        x: 10.0,
        y: 20.0,
        width: 30.0,
        height: 40.0,
    };

    #[gpui::test]
    fn what_a_page_points_at_is_found_on_the_screen(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        screen.place_the_chat(600.0);
        let chat = screen.chat();
        let panel = screen.show_panel();
        let place = screen.place_of_panel();
        let cases = [(chat, (0.0, 56.0)), (panel, (place.x, place.y))];
        for (pane, (left, top)) in cases {
            let frame = screen.frame_in(&pane, ANCHOR);
            let (across, down) = (frame.x - left, frame.y - top);
            assert_eq!((across, down), (10.0, 20.0), "{pane}");
            assert_eq!((frame.width, frame.height), (30.0, 40.0), "{pane}");
        }
    }

    #[gpui::test]
    fn a_page_in_front_is_led_to_its_top(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        let chat = screen.chat();
        let panel = screen.show_panel();
        screen.tap_the_status_bar(Page::Files);
        assert!(screen.told(&panel).contains(TO_THE_TOP));
        assert!(!screen.told(&chat).contains(TO_THE_TOP));
        screen.tap_the_status_bar(Page::Thread);
        assert!(screen.told(&chat).contains(TO_THE_TOP));
    }

    #[gpui::test]
    fn a_file_in_front_is_led_to_its_first_line(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("long.txt", &"line\n".repeat(400));
        screen.open_path("long.txt");
        screen.scroll_code((0.0, -2_000.0));
        assert!(screen.reach_in_code().1.before > 0.0);
        screen.tap_the_status_bar(Page::Code);
        assert!(screen.reach_in_code().1.before <= 0.0);
    }

    #[gpui::test]
    fn a_page_loads_until_it_says_it_is_there(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        assert!(screen.is_loading(Page::Thread));
        let chat = screen.chat();
        screen.say_ready(&chat);
        assert!(!screen.is_loading(Page::Thread));
        assert!(!screen.is_loading(Page::Threads), "no web page");
    }

    #[gpui::test]
    fn a_tab_that_comes_back_is_covered_as_its_place_is_now(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open browser");
        let web = screen.shown_pane();
        screen.browsed_to(&web, "https://a.test/");
        let name = screen.tabs().concat();
        screen.open_file("two.rs");
        screen.show_tab(&name);
        let view = screen.view_of(&web);
        assert!(view.is_some(), "a web page");
        let right = Some(CardSide::Right);
        screen.cover(Page::Code, (0.2, Touches::LetThrough, right));
        let covered = (Some(0.2), Some(Touches::LetThrough), Some(right));
        assert_eq!(screen.cover_of(&web), covered);
        screen.show_tab("two.rs");
        screen.cover(Page::Code, (0.0, Touches::Taken, None));
        screen.show_tab(&name);
        assert_eq!(screen.view_of(&web), view, "the same page");
        let free = (Some(0.0), Some(Touches::Taken), Some(None));
        assert_eq!(screen.cover_of(&web), free);
    }
}

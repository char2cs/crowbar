use panehost::{ExtensionView, PaneDisplay, PaneHost};
use protocol::{ExtensionId, HostId, PaneId, WishAnchor};
use sheet::Frame;
use stage::Page;
use webview::{Handle, KeyboardMotion, Placement, Touches};

use crate::workspace::Workspace;
use crate::workspace::pane::page::frame::placing::within;
use crate::workspace::pane::page::pages::Place;
use crate::workspace::part::trouble::Trouble as _;

const OPAQUE: f32 = 1.0;

impl Workspace {
    pub fn place_with_keyboard(
        &mut self,
        page: Page,
        place: Place,
        motion: KeyboardMotion,
    ) {
        if let Some(held) = self.pages.place_on(page) {
            *held = Some(place);
        }
        let placement = Placement {
            page: within(place.0),
            clip: within(place.1),
            opacity: OPAQUE,
        };
        let move_it = |handle: &Handle| handle.place_with_keyboard(placement, motion);
        self.on_page(page, move_it);
    }

    pub fn darken(
        &self,
        page: Page,
        shade: f32,
    ) {
        self.on_page(page, |handle| handle.darken(shade));
    }

    pub fn set_touches(
        &self,
        page: Page,
        touches: Touches,
    ) {
        self.on_page(page, |handle| handle.set_touches(touches));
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

    fn on_page(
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

    fn pane_on(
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
    fn the_chat_moves_with_the_keyboard_and_stays_there(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.place_the_chat(600.0);
        screen.raise_the_keyboard(300.0);
        assert_eq!(screen.moves_of_the_chat(), [600.0, 300.0]);
        screen.show_thread("t1");
        assert_eq!(screen.moves_of_the_chat().last(), Some(&300.0));
    }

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
    fn a_page_loads_until_it_says_it_is_there(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        assert!(screen.is_loading(Page::Thread));
        let chat = screen.chat();
        screen.say_ready(&chat);
        assert!(!screen.is_loading(Page::Thread));
        assert!(!screen.is_loading(Page::Threads), "no web page");
    }
}

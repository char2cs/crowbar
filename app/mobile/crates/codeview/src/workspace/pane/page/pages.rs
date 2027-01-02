use std::collections::BTreeMap;

use browser::PageState;
use browserbar::BrowserBar;
use gpui::{Entity, Subscription};
use panehost::{Keyboard, PaneHost, VisiblePane, WindowLook};
use protocol::{PaneId, WishAnchor};
use sheet::Frame;
use stage::Page;
use stageview::WebPlace;
use webview::{CardSide, Corners, ParentWindow, Touches};

pub(crate) type Cover = (f32, Touches, Option<CardSide>);

pub(crate) struct Pages {
    pub(crate) host: PaneHost,
    pub(crate) parent: ParentWindow,
    pub(crate) code: Option<WebPlace>,
    pub(crate) panel: Option<WebPlace>,
    pub(crate) chat: Option<WebPlace>,
    pub(crate) waiting: Option<webview::Bounds>,
    pub(crate) dialog: Option<(VisiblePane, Option<WebPlace>)>,
    pub(crate) covers: BTreeMap<Page, Cover>,
    pub(crate) look: WindowLook,
    pub(crate) keys: Keyboard,
    pub(crate) chat_corners: Corners,
    pub(crate) docks: BTreeMap<PaneId, u32>,
    pub(crate) bars: BTreeMap<PaneId, (Entity<BrowserBar>, Subscription)>,
    pub(crate) visits: BTreeMap<PaneId, PageState>,
}

ui::opaque_debug!(Pages);

impl Pages {
    pub(crate) fn new(
        (host, parent): (PaneHost, ParentWindow),
        look: WindowLook,
    ) -> Self {
        Self {
            host,
            parent,
            code: None,
            panel: None,
            chat: None,
            waiting: None,
            dialog: None,
            covers: BTreeMap::new(),
            look,
            keys: Keyboard::Shell,
            chat_corners: Corners::default(),
            docks: BTreeMap::new(),
            bars: BTreeMap::new(),
            visits: BTreeMap::new(),
        }
    }

    pub(crate) fn place_on(
        &mut self,
        page: Page,
    ) -> Option<&mut Option<WebPlace>> {
        match page {
            Page::Thread => Some(&mut self.chat),
            Page::Code => Some(&mut self.code),
            Page::Files => Some(&mut self.panel),
            Page::Threads => None,
        }
    }

    pub(super) fn cover_on(
        &mut self,
        page: Page,
    ) -> &mut Cover {
        self.covers
            .entry(page)
            .or_insert((0.0, Touches::Taken, None))
    }

    pub(crate) fn frame_in(
        &self,
        page: Option<Page>,
        within: WishAnchor,
    ) -> Frame {
        let place = match page {
            Some(Page::Thread) => self.chat,
            Some(Page::Code) => self.code,
            Some(Page::Files) => self.panel,
            Some(Page::Threads) => None,
            None => self.dialog.as_ref().and_then(|(_, place)| *place),
        };
        let origin = place.map_or_default(|place| place.page.origin);
        Frame {
            x: narrowed(within.x) + f32::from(origin.x),
            y: narrowed(within.y) + f32::from(origin.y),
            width: narrowed(within.width),
            height: narrowed(within.height),
        }
    }
}

#[expect(
    clippy::cast_possible_truncation,
    reason = "a place on the screen fits an f32"
)]
pub(crate) fn narrowed(length: f64) -> f32 {
    length as f32
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_menu_opens_where_the_page_was_touched(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        let panel = screen.show_panel();
        screen.page_menu(&panel, (10.0, 20.0));
        let (anchor, page) = (screen.menu_anchor(), screen.place_of_panel());
        assert!((anchor.x - page.x - 10.0).abs() < 0.5, "{anchor:?}");
        assert!((anchor.y - page.y - 20.0).abs() < 0.5, "{anchor:?}");
    }
}

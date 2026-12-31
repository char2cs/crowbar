use std::collections::BTreeMap;

use browserbar::BrowserBar;
use gpui::{Bounds, Entity, Pixels, Subscription};
use panehost::{PaneHost, WindowLook, chat_type};
use protocol::PaneId;
use webview::ParentWindow;

use crate::workspace::part::trouble::Trouble as _;

pub(crate) type Place = (Bounds<Pixels>, Bounds<Pixels>);

pub(crate) struct Pages {
    pub(crate) host: PaneHost,
    pub(crate) parent: ParentWindow,
    pub(crate) code: Option<Place>,
    pub(crate) panel: Option<Place>,
    pub(crate) chat: Option<Place>,
    pub(crate) look: WindowLook,
    pub(crate) bars: BTreeMap<PaneId, (Entity<BrowserBar>, Subscription)>,
}

ui::opaque_debug!(Pages);

impl Pages {
    pub(crate) fn new((mut host, parent): (PaneHost, ParentWindow)) -> Self {
        if let Some(chat) = chat_type().or_tell("keeping a chat ready") {
            host.keep_ready(chat);
        }
        Self {
            host,
            parent,
            code: None,
            panel: None,
            chat: None,
            look: WindowLook::default(),
            bars: BTreeMap::new(),
        }
    }

    pub(crate) fn point_in(
        &self,
        pane: &PaneId,
        (x, y): (f64, f64),
    ) -> sheet::Point {
        let is_panel = self.host.is_panel(pane);
        let panel = self.panel.filter(|_| is_panel);
        let place = panel.or(self.code.filter(|_| !is_panel));
        let origin = place.map_or_default(|(page, _)| page.origin);
        sheet::Point {
            x: narrowed(x) + f32::from(origin.x),
            y: narrowed(y) + f32::from(origin.y),
        }
    }
}

#[expect(
    clippy::cast_possible_truncation,
    reason = "a place on the screen fits an f32"
)]
fn narrowed(length: f64) -> f32 {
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

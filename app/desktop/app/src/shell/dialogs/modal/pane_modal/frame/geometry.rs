use gpui::{Bounds, Pixels, Size, point, px, size};
use panehost::VisiblePane;

use crate::shell::dialogs::modal::pane_modal::PaneModal;
use crate::shell::dialogs::modal::pane_modal::frame::look::body_corners;
use crate::shell::window::frame::pixels;

pub(crate) const HEADER_HEIGHT: f32 = 44.0;

impl PaneModal {
    pub(crate) fn visible_card(
        &self,
        window: Size<Pixels>,
    ) -> VisiblePane {
        let body = pixels::to_bounds(self.body_bounds(window));
        let Some(page) = self.hosting.clone() else {
            return VisiblePane::whole(self.pane.clone(), body, body_corners());
        };
        VisiblePane::modal(page, body, body_corners())
            .unwrap_or_else(|_| VisiblePane::whole(self.pane.clone(), body, body_corners()))
    }

    pub(crate) fn card_bounds(
        &self,
        window: Size<Pixels>,
    ) -> Bounds<Pixels> {
        let header = px(HEADER_HEIGHT);
        let wanted = px(f32::from(self.wanted)) + header;
        let (width, height) = self.size.extent(window, wanted);
        let left = ((window.width - width) / 2.0).max(px(0.0));
        let top = self.size.top(window.height, height);
        Bounds::new(point(left, top), size(width, height))
    }

    pub(crate) fn body_bounds(
        &self,
        window: Size<Pixels>,
    ) -> Bounds<Pixels> {
        let card = self.card_bounds(window);
        let header = px(HEADER_HEIGHT).min(card.size.height);
        Bounds::new(
            point(card.origin.x, card.origin.y + header),
            size(card.size.width, card.size.height - header),
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::dialogs::modal::pane_modal::test_support::modal;

    const WINDOW: (f32, f32) = (1280.0, 800.0);

    #[test]
    fn the_page_sits_below_the_native_header_inside_the_card() {
        let held = modal();
        let window = size(px(WINDOW.0), px(WINDOW.1));
        let card = held.card_bounds(window);
        let body = held.body_bounds(window);
        assert_eq!(body.origin.y, card.origin.y + px(HEADER_HEIGHT));
        assert_eq!(body.size.height, card.size.height - px(HEADER_HEIGHT));
        assert_eq!(body.size.width, px(440.0));
        let shown = held.visible_card(window);
        assert_eq!(shown.pane, held.pane);
        assert_eq!(shown.bounds, pixels::to_bounds(body));
    }

    #[test]
    fn the_card_grows_with_what_its_page_asks_for() {
        let mut held = modal();
        let window = size(px(WINDOW.0), px(WINDOW.1));
        let least = held.card_bounds(window).size.height;
        held.wanted = 400;
        let grown = held.card_bounds(window).size.height;
        assert_eq!(least, px(200.0));
        assert_eq!(grown, px(400.0 + HEADER_HEIGHT));
    }
}

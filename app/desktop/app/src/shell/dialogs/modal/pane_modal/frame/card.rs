use gpui::{
    Context, InteractiveElement, IntoElement, MouseButton, ParentElement, Render, Styled, Window,
    div, px, rgba,
};
use ui::{Surface, Theme};

use crate::shell::dialogs::modal::pane_modal::PaneModal;
use crate::shell::dialogs::modal::pane_modal::frame::look::{RADIUS, SCRIM, shadows};

impl Render for PaneModal {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let at = self.card_bounds(window.viewport_size());
        let dismiss = cx.listener(|this, _, _, cx| this.backdrop(cx));
        let card = div()
            .debug_selector(|| "pane-modal-card".into())
            .absolute()
            .left(at.origin.x)
            .top(at.origin.y)
            .w(at.size.width)
            .h(at.size.height)
            .rounded(px(RADIUS))
            .bg(palette.background())
            .shadow(shadows(palette.border()))
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .child(self.header(window, cx));
        div()
            .occlude()
            .size_full()
            .bg(rgba(SCRIM))
            .on_mouse_down(MouseButton::Left, dismiss)
            .child(card)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, point};

    use super::*;
    use crate::shell::dialogs::modal::pane_modal::test_support::{asking_modal, heard_from, modal};
    use crate::shell::dialogs::modal::pane_modal_event::PaneModalEvent;

    #[gpui::test]
    fn a_press_on_the_scrim_closes_a_modal_whose_page_never_asked_and_one_on_the_card_does_not(
        cx: &mut TestAppContext
    ) {
        let (_, heard, cx) = heard_from(cx, modal());
        let card = cx.debug_bounds("pane-modal-card").expect("a card");
        cx.simulate_click(card.center(), Modifiers::none());
        assert_eq!(heard.borrow().len(), 0, "the card");
        cx.simulate_click(point(px(2.0), px(2.0)), Modifiers::none());
        assert_eq!(*heard.borrow(), [PaneModalEvent::Close], "the scrim");
    }

    #[gpui::test]
    fn a_press_on_the_scrim_asks_a_page_that_handles_dismissal(cx: &mut TestAppContext) {
        let (_, heard, cx) = heard_from(cx, asking_modal());
        cx.simulate_click(point(px(2.0), px(2.0)), Modifiers::none());
        assert_eq!(*heard.borrow(), [PaneModalEvent::AskDismiss]);
    }
}

use gpui::{Context, Div, InteractiveElement, ParentElement, Styled, Window, div, px};
use ui::{Button, ButtonVariant, IconButton, IconName, Spinner, Surface, Theme};

use crate::shell::dialogs::modal::pane_modal::PaneModal;
use crate::shell::dialogs::modal::pane_modal::frame::geometry::HEADER_HEIGHT;
use crate::shell::dialogs::modal::pane_modal_event::PaneModalEvent;

const HEADER_PAD: f32 = 16.0;
const HEADER_GAP: f32 = 8.0;

impl PaneModal {
    pub(super) fn header(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        div()
            .debug_selector(|| "pane-modal-header".into())
            .flex()
            .items_center()
            .gap(px(HEADER_GAP))
            .h(px(HEADER_HEIGHT))
            .px(px(HEADER_PAD))
            .border_b_1()
            .border_color(palette.border())
            .child(self.heading(window, cx))
            .child(self.actions(cx))
    }

    fn heading(
        &self,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Div {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        div()
            .flex()
            .flex_1()
            .min_w_0()
            .overflow_hidden()
            .items_center()
            .gap(px(HEADER_GAP))
            .text_size(ui::text_size::SM)
            .child(
                div()
                    .text_color(palette.muted_foreground())
                    .child(self.attribution.label()),
            )
            .child(
                div()
                    .text_color(palette.foreground())
                    .child(self.heading_text()),
            )
    }

    fn actions(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let approval = self.needs_approval.then(|| {
            let open = Button::new("pane-modal-approval", "Open Settings")
                .variant(ButtonVariant::Outline)
                .on_click(cx.listener(|_, _, _, cx| cx.emit(PaneModalEvent::OpenApproval)));
            div()
                .debug_selector(|| "pane-modal-approval".into())
                .child(open)
        });
        let busy = self
            .busy
            .then(|| Spinner::new("pane-modal-busy").on(Surface::Window));
        let close = IconButton::new("pane-modal-close", IconName::X)
            .tooltip("Close")
            .on_click(cx.listener(|this, _, _, cx| this.close_button(cx)));
        div()
            .flex()
            .flex_none()
            .items_center()
            .gap(px(HEADER_GAP))
            .children(approval)
            .children(busy)
            .child(close)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext};

    use super::*;
    use crate::shell::dialogs::modal::pane_modal::test_support::{heard_from, modal};

    #[gpui::test]
    fn the_close_button_closes_a_modal_whose_page_never_asked_busy_or_not(cx: &mut TestAppContext) {
        let (view, heard, cx) = heard_from(cx, modal());
        view.update(cx, PaneModal::work_started);
        cx.run_until_parked();
        view.update(cx, PaneModal::work_finished);
        view.update(cx, PaneModal::work_started);
        cx.run_until_parked();
        let header = cx.debug_bounds("pane-modal-header").expect("a header");
        let close = gpui::point(header.right() - px(24.0), header.center().y);
        cx.simulate_click(close, Modifiers::none());
        assert_eq!(*heard.borrow(), [PaneModalEvent::Close]);
    }

    #[gpui::test]
    fn a_modal_that_needs_approval_offers_the_settings_page(cx: &mut TestAppContext) {
        let (view, heard, cx) = heard_from(cx, modal());
        view.update(cx, PaneModal::needs_approval);
        cx.run_until_parked();
        let button = cx.debug_bounds("pane-modal-approval").expect("a button");
        cx.simulate_click(button.center(), Modifiers::none());
        assert_eq!(*heard.borrow(), [PaneModalEvent::OpenApproval]);
    }
}

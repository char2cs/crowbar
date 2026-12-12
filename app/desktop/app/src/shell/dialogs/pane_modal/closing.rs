use std::time::Duration;

use gpui::Context;

use crate::shell::dialogs::pane_modal::PaneModal;
use crate::shell::dialogs::pane_modal::dismissal::Dismissal;
use crate::shell::dialogs::pane_modal_event::PaneModalEvent;

const FORCE_CLOSE_AFTER: Duration = Duration::from_millis(300);

impl PaneModal {
    #[cfg_attr(
        not(test),
        expect(
            dead_code,
            reason = "the modal.onDismissRequest frame that calls it lands with the page SDK frames"
        )
    )]
    pub(crate) fn page_handles_dismiss(&mut self) {
        self.dismissal = Dismissal::AsksPage;
    }

    pub(crate) fn backdrop(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let event = self.dismissal.ask();
        cx.emit(event);
    }

    pub(crate) fn escape(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.dismissal.was_asked() {
            return self.close_button(cx);
        }
        self.backdrop(cx);
    }

    pub(crate) fn close_button(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let event = self.dismissal.ask();
        cx.emit(event);
        if event == PaneModalEvent::Close || self.force_close.is_some() {
            return;
        }
        self.force_close = Some(cx.spawn(async move |this, cx| {
            cx.background_executor().timer(FORCE_CLOSE_AFTER).await;
            note_if_gone(this.update(cx, |_, cx| cx.emit(PaneModalEvent::Close)));
        }));
    }
}

fn note_if_gone<E: std::fmt::Display>(closed: Result<(), E>) {
    if let Err(error) = closed {
        tracing::debug!(%error, "the modal was gone before its forced close");
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::dialogs::pane_modal::test_support::{asking_modal, heard_from, modal};

    #[gpui::test]
    fn the_scrim_and_escape_ask_a_page_that_handles_dismissal_and_the_second_escape_forces_it(
        cx: &mut TestAppContext
    ) {
        let (view, heard, cx) = heard_from(cx, asking_modal());
        view.update(cx, PaneModal::backdrop);
        view.update(cx, PaneModal::escape);
        cx.executor().advance_clock(FORCE_CLOSE_AFTER);
        cx.run_until_parked();
        let asked = PaneModalEvent::AskDismiss;
        assert_eq!(
            *heard.borrow(),
            [asked, asked, PaneModalEvent::Close],
            "the second escape"
        );
    }

    #[gpui::test]
    fn a_first_escape_only_asks_the_page(cx: &mut TestAppContext) {
        let (view, heard, cx) = heard_from(cx, asking_modal());
        view.update(cx, PaneModal::escape);
        cx.executor().advance_clock(FORCE_CLOSE_AFTER * 2);
        cx.run_until_parked();
        assert_eq!(*heard.borrow(), [PaneModalEvent::AskDismiss]);
    }

    #[gpui::test]
    fn the_close_button_asks_the_page_then_closes_after_300_ms(cx: &mut TestAppContext) {
        let (view, heard, cx) = heard_from(cx, asking_modal());
        view.update(cx, PaneModal::close_button);
        cx.executor().advance_clock(Duration::from_millis(299));
        cx.run_until_parked();
        assert_eq!(*heard.borrow(), [PaneModalEvent::AskDismiss], "not yet");
        cx.executor().advance_clock(Duration::from_millis(1));
        cx.run_until_parked();
        assert_eq!(
            *heard.borrow(),
            [PaneModalEvent::AskDismiss, PaneModalEvent::Close]
        );
    }

    #[gpui::test]
    fn a_page_without_a_handler_is_closed_at_once_by_every_way_out(cx: &mut TestAppContext) {
        let (view, heard, cx) = heard_from(cx, modal());
        view.update(cx, PaneModal::backdrop);
        view.update(cx, PaneModal::escape);
        view.update(cx, PaneModal::close_button);
        assert_eq!(*heard.borrow(), [PaneModalEvent::Close; 3]);
    }
}

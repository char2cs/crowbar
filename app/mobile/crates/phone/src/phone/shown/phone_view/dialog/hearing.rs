use gpui::{App, Context, Window};
use panehost::HostEvent;
use serde_json::Value;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::dialog::dialog_view::DialogView;

impl PhoneView {
    pub(crate) fn is_of_the_dialog(
        &self,
        told: &HostEvent,
        cx: &App,
    ) -> bool {
        let shown = self.work.desk.read(cx).dialog();
        let (HostEvent::TitleChanged { pane, .. }
        | HostEvent::ModalClosed { pane, .. }
        | HostEvent::ModalBusy { pane, .. }
        | HostEvent::ModalHandlesDismiss { pane }
        | HostEvent::ModalNeedsApproval { pane }
        | HostEvent::ModalDismissAnswered { pane, .. }) = told
        else {
            return false;
        };
        shown.as_ref() == Some(pane)
    }

    pub(crate) fn follow_the_dialog(
        &mut self,
        asked: (&str, Option<&str>, &Value),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (extension, space, then) = asked;
        let pane = self.work.desk.read(cx).chat();
        let pane = pane.as_ref().map(protocol::PaneId::as_str);
        if let Some(outcome) = self
            .ports
            .pages
            .follow_dialog((extension, space), pane, then)
        {
            self.hear_outcome(outcome, window, cx);
        }
    }

    pub(crate) fn hear_the_dialog(
        &mut self,
        told: &HostEvent,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(dialog) = self.dialog.as_mut() else {
            return;
        };
        match told {
            HostEvent::TitleChanged { title, .. } => {
                let title = title.as_str();
                dialog.view.update(cx, |view, cx| view.name(title, cx));
            },
            HostEvent::ModalClosed { result, .. } => {
                self.finish_the_dialog(result.clone(), window, cx);
            },
            HostEvent::ModalDismissAnswered { close: true, .. } => {
                self.finish_the_dialog(None, window, cx);
            },
            HostEvent::ModalDismissAnswered { close: false, .. } => dialog.is_asked = false,
            HostEvent::ModalNeedsApproval { .. } => {
                dialog.view.update(cx, DialogView::needs_approval);
            },
            HostEvent::ModalHandlesDismiss { .. } => dialog.asks_the_page = true,
            HostEvent::ModalBusy { busy: true, .. } => {
                dialog.view.update(cx, DialogView::start_work);
            },
            HostEvent::ModalBusy { busy: false, .. } => {
                dialog.view.update(cx, DialogView::finish_work);
            },
            _ => {},
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::Command;
    use stage::Page;

    use crate::phone::shown::phone_view::dialog::test_support::{
        DONE, REGISTER, asked, asking, is_open,
    };

    #[gpui::test]
    fn a_dialog_s_page_stands_over_everything_and_its_answer_is_sent(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        let address = opened.web.address();
        assert!(address.contains("git/discard.html"), "{address}");
        assert_eq!(opened.part_label("dialog-title"), "Discard changes");
        assert_eq!(opened.button_at(), None);
        opened.web.say(REGISTER);
        opened.web.say(DONE);
        assert!(!is_open(&mut opened));
        assert!(opened.asked_any(|sent| matches!(sent, Command::CloseModal(_))));
        assert_eq!(opened.standing().0, Page::Thread, "what follows is opened");
    }

    #[gpui::test]
    fn a_page_that_asks_first_keeps_the_dialog_until_it_answers(cx: &mut TestAppContext) {
        for (closes, stays) in [("false", true), ("true", false)] {
            let mut opened = asking(cx);
            opened.press_part("dialog-cancel");
            assert!(opened.web.heard("modal.dismissRequest"));
            assert!(is_open(&mut opened));
            let answer = format!(r#"{{"sdk":1,"kind":"modal.dismissAnswer","close":{closes}}}"#);
            opened.web.say(&answer);
            assert_eq!(is_open(&mut opened), stays, "{answer}");
        }
    }
}

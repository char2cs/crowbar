use std::rc::Rc;

use gpui::{App, AppContext as _, Context, Pixels, Window};
use pagefeed::{modal_attribution, modal_page};
use panehost::VisiblePane;
use protocol::ModalResult;
use settings::PageId;
use stageview::{Cover, WebPage};
use store::extensions::ModalOpening;
use webview::{Bounds, Corners, KeyboardMotion};

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::dialog::Dialog;
use crate::phone::shown::phone_view::dialog::dialog_cover::DialogCover;
use crate::phone::shown::phone_view::dialog::dialog_event::DialogEvent;
use crate::phone::shown::phone_view::dialog::dialog_frame::DialogFrame;
use crate::phone::shown::phone_view::dialog::dialog_view::DialogView;

impl PhoneView {
    pub(crate) fn open_dialog(
        &mut self,
        opening: &ModalOpening,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.arrival.is_some() {
            return self.dialog_closed(None, cx);
        }
        let page = modal_page(opening);
        let page = VisiblePane::modal(page, Bounds::default(), Corners::default());
        let words = (
            opening.modal.title.as_str(),
            &*modal_attribution(opening).label(),
        );
        match page {
            Ok(page) => self.show_dialog((words, page), window, cx),
            Err(error) => {
                self.ports.fail(&error.to_string());
                self.dialog_closed(None, cx);
            },
        }
    }

    pub(crate) fn show_dialog(
        &mut self,
        shown: ((&str, &str), VisiblePane),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (words, page) = shown;
        let desk = &self.work.desk;
        let frame = Rc::new(DialogFrame(desk.clone()));
        let hole = cx.new(|_| WebPage::new(frame));
        let safe_area = Rc::clone(&self.ports.safe_area);
        let view = cx.new(|_| DialogView::new(words, hole, safe_area));
        let heard = cx.subscribe_in(&view, window, |view, _, event, window, cx| {
            view.hear_the_dialog_s_header(*event, window, cx);
        });
        let extension = extension_of(&page);
        let settings_on = page
            .panel
            .as_ref()
            .and_then(|_| self.ports.places.shown_host());
        desk.update(cx, |desk, cx| desk.show_dialog(page, cx));
        self.dialog = Some(Dialog {
            view,
            extension,
            settings_on,
            is_asked: false,
            asks_the_page: false,
            _heard: heard,
        });
        self.lay_the_cover(cx);
        self.give_the_keyboard_to_the_shown_page(window, cx);
    }

    pub(crate) fn is_covered(
        &self,
        cx: &App,
    ) -> bool {
        self.stage.read(cx).is_covered()
    }

    pub(crate) fn is_dialog_busy(
        &self,
        cx: &App,
    ) -> bool {
        let dialog = self.dialog.as_ref();
        dialog.is_some_and(|dialog| {
            dialog.view.read(cx).is_busy() || self.work.desk.read(cx).is_dialog_loading()
        })
    }

    pub(crate) fn lay_the_cover(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let dialog = self.dialog.as_ref();
        let cover = dialog.map(|dialog| Rc::new(DialogCover(dialog.view.clone())) as Rc<dyn Cover>);
        self.stage.update(cx, |stage, cx| stage.cover(cover, cx));
        cx.notify();
    }

    pub(crate) fn make_room_in_the_dialog(
        &self,
        moved: (Pixels, KeyboardMotion),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(dialog) = &self.dialog {
            dialog
                .view
                .update(cx, |view, cx| view.make_room(moved, window, cx));
        }
    }

    fn hear_the_dialog_s_header(
        &mut self,
        event: DialogEvent,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            DialogEvent::Cancelled => self.cancel_the_dialog(window, cx),
            DialogEvent::OpensSettings => {
                let extension = self.dialog.as_ref();
                let extension = extension.and_then(|dialog| dialog.extension.as_deref());
                let page = extension.map(PageId::of_extension);
                self.finish_the_dialog(None, window, cx);
                self.open_settings(page);
            },
        }
    }

    fn cancel_the_dialog(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let waits = self.dialog.as_mut().is_some_and(|dialog| {
            let is_first = !std::mem::replace(&mut dialog.is_asked, true);
            is_first && dialog.asks_the_page
        });
        if waits {
            return self
                .work
                .desk
                .update(cx, |desk, _| desk.ask_the_dialog_to_close());
        }
        self.finish_the_dialog(None, window, cx);
    }

    pub(crate) fn finish_the_dialog(
        &mut self,
        result: Option<ModalResult>,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.dialog.is_none() {
            return;
        }
        self.take_down_the_dialog(cx);
        self.dialog_closed(result, cx);
        self.follow(window, cx);
    }

    fn dialog_closed(
        &self,
        result: Option<ModalResult>,
        cx: &mut Context<'_, Self>,
    ) {
        self.threads
            .update(cx, |threads, cx| threads.dialog_closed(result, cx));
    }

    pub(crate) fn take_down_the_dialog(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.dialog = None;
        self.work.desk.update(cx, codeview::Workspace::close_dialog);
        self.lay_the_cover(cx);
    }
}

fn extension_of(page: &VisiblePane) -> Option<String> {
    let modal = page.modal.as_ref().map(|modal| &modal.extension);
    let panel = page.panel.as_ref().map(|panel| &panel.extension);
    modal.or(panel).cloned()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::Command;

    use crate::phone::shown::phone_view::dialog::test_support::{ROW, asked, asking, has, is_open};

    #[gpui::test]
    fn a_dialog_that_is_called_off_brings_the_row_back(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        assert!(!has(&mut opened, ROW));
        opened.press_part("dialog-cancel");
        assert!(!is_open(&mut opened));
        assert!(has(&mut opened, ROW));
        assert!(!opened.asked_any(|sent| matches!(sent, Command::CloseModal(_))));
    }

    #[gpui::test]
    fn a_page_that_never_answers_is_closed_by_a_second_press(cx: &mut TestAppContext) {
        let mut opened = asking(cx);
        opened.press_part("dialog-cancel");
        opened.press_part("dialog-cancel");
        assert!(!is_open(&mut opened));
    }

    #[gpui::test]
    fn a_dialog_goes_with_its_extension(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        opened.desk.gone.replace(Some("Git is off".to_owned()));
        opened.change();
        assert!(!is_open(&mut opened));
        assert!(has(&mut opened, ROW));
    }
}

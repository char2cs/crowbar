use editorview::{DocumentRequest, Landing};
use gpui::{Context, Window};
use layout::Command;
use protocol::PaneId;
use ui::{ToastContent, ToastKind};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;

type Read = Result<store::DocumentText, editor::OpenFailure>;

impl Workspace {
    pub(crate) fn document_asked(
        &mut self,
        request: DocumentRequest,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            DocumentRequest::Read { pane, read } => self.land((&pane, read), window, cx),
            DocumentRequest::Retry { pane } => {
                self.editors.retry(&pane);
                cx.notify();
            },
            DocumentRequest::Dirty { pane, dirty: true } => {
                self.turned_dirty(pane, cx);
                self.save_waiting();
            },
            DocumentRequest::Dirty { pane, dirty: false } => {
                self.editors.discard_draft(&pane);
                self.editors.take_up_disk(&pane, cx);
                self.turned_clean(&pane, cx);
                self.send_preview_texts(&pane, cx);
            },
            DocumentRequest::Paused { pane } => self.paused(&pane, cx),
            DocumentRequest::Said(outcome) => self.hear(outcome, cx),
            other => self.disk_asked(other, window, cx),
        }
    }

    fn land(
        &mut self,
        (pane, read): (&PaneId, Read),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match self.editors.land(pane, read) {
            Landing::Shown => self.settle(pane, cx),
            Landing::Refused(failure) => return self.refuse(pane, &failure, cx),
            Landing::Quiet => {},
        }
        self.editors.prepare(pane, window, cx);
        self.refresh(cx);
        self.send_page_text(pane, cx);
        self.send_preview_texts(pane, cx);
    }

    fn settle(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let instance = self.layout().pane(pane);
        let settled = instance.and_then(|held| editorview::EditorTarget::settled(&held.state));
        let Some(state) = settled else {
            return;
        };
        let pane = pane.clone();
        self.layout
            .apply(Command::SetPaneState { pane, state })
            .or_tell("settling a file");
        cx.emit(Event::Changed);
    }

    fn refuse(
        &mut self,
        pane: &PaneId,
        failure: &editor::OpenFailure,
        cx: &mut Context<'_, Self>,
    ) {
        let said = ToastContent::new(ToastKind::Error, failure.message()).titled(failure.title());
        self.show_toast(&format!("refused:{pane}"), said, cx);
        self.layout
            .withdraw(pane)
            .or_tell("taking back a refused tab");
        self.refresh(cx);
    }

    fn paused(
        &self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.editors.leads(pane, cx) {
            return;
        }
        self.editors.keep_draft(pane, cx);
        self.send_preview_texts(pane, cx);
        if self.choices.saves_by_itself && self.reaches(pane) {
            self.editors.autosave(pane, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use editorview::FakeDocuments;
    use gpui::TestAppContext;
    use layout::Layout;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_file_that_cannot_be_read_leaves_no_tab_behind(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.refusing("gone.rs", 404);
        screen.open_path("gone.rs");
        assert_eq!(screen.tabs(), ["New tab"]);
        assert_eq!(screen.toasts().len(), 1, "and it is said why");
    }

    #[gpui::test]
    fn unsaved_text_is_there_again_even_without_its_tab(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.type_into_file("un");
        screen.leave();
        let documents = Rc::<FakeDocuments>::clone(&screen.documents);
        let mut again = Screen::started_again(cx, (documents, Layout::default()));
        again.open_path("a.rs");
        assert_eq!(again.text_of("a.rs"), "unsaved");
        assert!(again.is_marked("a.rs"));
    }

    #[gpui::test]
    fn a_new_file_without_a_name_keeps_its_text_over_a_restart(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open new-file");
        screen.type_into_file("hello");
        screen.leave();
        let kept = (
            Rc::<FakeDocuments>::clone(&screen.documents),
            screen.saved(),
        );
        let mut again = Screen::started_again(cx, kept);
        assert_eq!(again.shown_text(), "hello");
        assert!(again.is_marked("Untitled"));
        again.save();
        again.answer_alert("Save", Some("src/new.rs"));
        again.press("new tab");
        again.press("open new-file");
        assert_eq!(again.shown_text(), "", "its name is free again");
    }

    #[gpui::test]
    fn typing_marks_the_tab_until_the_text_is_as_saved(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        assert!(!screen.is_marked("a.rs"));
        screen.type_into_file("x");
        assert!(screen.is_marked("a.rs"));
        screen.keys("backspace");
        assert!(!screen.is_marked("a.rs"));
    }
}

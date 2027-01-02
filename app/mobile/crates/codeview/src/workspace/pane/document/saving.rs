mod keeping;
mod naming;
pub(crate) mod standing;
mod waiting;

use editorview::{DocumentRequest, FileNotice};
use gpui::{App, Context, Window};
use protocol::PaneId;

use crate::workspace::Workspace;
use crate::workspace::pane::document::saving::standing::Standing;
use crate::workspace::question::inquiry::Inquiry;

impl Workspace {
    pub fn save_shown(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(pane) = self.shown_pane() {
            self.save_pane(&pane, window, cx);
        }
    }

    pub fn keep_unsaved(
        &self,
        cx: &App,
    ) {
        self.editors.keep_drafts(&self.dirty.all(), cx);
    }

    pub(crate) fn save_asked(
        &mut self,
        request: DocumentRequest,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            DocumentRequest::Save { pane } => self.save_pane(&pane, window, cx),
            DocumentRequest::Saved { pane, text } => {
                self.editors.saved(&pane, &text, cx);
                self.editors.write_ended(&pane, cx);
            },
            DocumentRequest::SaveConflicted { pane } => {
                self.stop_waiting(&pane, cx);
                self.editors.write_conflicted(&pane, cx);
                self.closing.remove(&pane);
            },
            DocumentRequest::SaveGone { pane } => {
                self.stop_waiting(&pane, cx);
                self.ask(Inquiry::Recreate(pane), cx);
            },
            DocumentRequest::StillGone { pane } => self.editors.write_new(&pane, cx),
            DocumentRequest::SaveFailed { pane, reason } => {
                self.editors.write_ended(&pane, cx);
                self.refuse_save((&pane, reason), cx);
            },
            DocumentRequest::RereadFailed { pane, reason } => {
                self.refuse_save((&pane, reason), cx);
            },
            DocumentRequest::SaveAbandoned { pane } => {
                self.stop_waiting(&pane, cx);
                self.closing.remove(&pane);
            },
            other => self.view_asked(other, window, cx),
        }
    }

    pub(crate) fn save_pane(
        &mut self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.editors.untitled_chat(pane).is_some() {
            return self.ask(Inquiry::Name(pane.clone(), None), cx);
        }
        if !self.reaches(pane) {
            return self.wait_to_save(pane, cx);
        }
        if self.editors.contains(pane) {
            return self.editors.save(pane, window, cx);
        }
        self.tell_page(pane, &protocol::ShellFrame::Save);
    }

    pub(crate) fn is_reachable(&self) -> bool {
        let thread = self.thread.as_ref();
        thread.is_some_and(|thread| (self.standing)(&thread.id) == Standing::Online)
    }

    pub(crate) fn refuse_save(
        &mut self,
        (pane, reason): (&PaneId, String),
        cx: &mut Context<'_, Self>,
    ) {
        self.closing.remove(pane);
        let said = FileNotice::SaveFailed { reason }.content();
        self.show_toast(&format!("save:{pane}"), said, cx);
    }

    pub(crate) fn host(&self) -> &str {
        let thread = self.thread.as_ref();
        thread.map_or("The computer", |thread| &thread.host)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_refused_save_is_told_and_keeps_the_change(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.type_into_file("x");
        screen.documents.hold_writes();
        screen.save();
        screen.documents.finish_write(Err(500));
        screen.settle();
        assert!(screen.is_marked("a.rs"));
        assert_eq!(screen.toasts().len(), 1);
    }

    const fn nothing_heard(_: &mut Screen<'_>) {}

    fn files_heard(screen: &mut Screen<'_>) {
        screen.hear(store::Outcome::FilesSynced {
            thread: "t1".to_owned(),
        });
    }

    #[gpui::test]
    fn typing_on_after_a_lost_answer_saves_over_the_own_write_unasked(cx: &mut TestAppContext) {
        const CASES: [fn(&mut Screen<'_>); 2] = [nothing_heard, files_heard];
        for hear in CASES {
            let mut screen = Screen::open(cx);
            screen.open_file("a.rs");
            screen.type_into_file("x");
            screen.documents.hold_writes();
            screen.save();
            screen.documents.lose_answer();
            screen.documents.answer_writes();
            screen.type_into_file("y");
            let told = screen.toasts().len();
            hear(&mut screen);
            screen.save();
            assert_eq!(screen.toasts().len(), told, "told of no change by others");
            let shown = screen.text_of("a.rs");
            assert_eq!(screen.documents.text_of("a.rs"), shown);
            assert!(!screen.is_marked("a.rs"));
        }
    }
}

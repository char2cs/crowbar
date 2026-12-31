use editorview::{DocumentRequest, FileNotice};
use gpui::{App, Context, Window};
use protocol::PaneId;
use ui::{ToastContent, ToastKind};

use crate::workspace::Workspace;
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
                self.editors.write_conflicted(&pane, cx);
                self.closing.remove(&pane);
            },
            DocumentRequest::SaveGone { pane } => self.ask(Inquiry::Recreate(pane), cx),
            DocumentRequest::StillGone { pane } => self.editors.write_new(&pane, cx),
            DocumentRequest::SaveFailed { pane, reason } => {
                self.editors.write_ended(&pane, cx);
                self.refuse_save((&pane, reason), cx);
            },
            DocumentRequest::RereadFailed { pane, reason } => {
                self.refuse_save((&pane, reason), cx);
            },
            DocumentRequest::SaveAbandoned { pane } => {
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
        if !self.is_reachable() {
            return self.wait_to_save(pane, cx);
        }
        if self.editors.contains(pane) {
            return self.editors.save(pane, window, cx);
        }
        self.tell_page(pane, &protocol::ShellFrame::Save);
    }

    pub(crate) fn save_waiting(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.is_reachable() {
            return;
        }
        for pane in std::mem::take(&mut self.waiting) {
            self.editors.autosave(&pane, cx);
        }
    }

    pub(crate) fn is_reachable(&self) -> bool {
        let thread = self.thread.as_ref();
        thread.is_some_and(|thread| (self.is_online)(&thread.id))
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

    fn wait_to_save(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.editors.keep_draft(pane, cx);
        self.waiting.insert(pane.clone());
        self.closing.remove(pane);
        let text = format!(
            "{} is offline. This file is saved when it is back.",
            self.host()
        );
        let said = ToastContent::new(ToastKind::Info, text);
        self.show_toast(&format!("save:{pane}"), said, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_save_without_a_connection_waits_and_says_so(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.type_into_file("x");
        screen.go_offline();
        screen.save();
        assert_eq!(screen.written(), None);
        assert_eq!(screen.text_of("a.rs"), "xsaved", "it stays readable");
        let said = screen.toasts();
        assert_eq!(
            said,
            ["Studio is offline. This file is saved when it is back."]
        );
        screen.come_back();
        assert_eq!(screen.written().as_deref(), Some("xsaved"));
        assert!(!screen.is_marked("a.rs"));
    }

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
}

use editorview::DocumentRequest;
use gpui::{Context, Window};
use protocol::PaneId;

use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(super) fn on_save_request(
        &mut self,
        request: DocumentRequest,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            DocumentRequest::Save { pane } => self.save_document(&pane, window, cx),
            DocumentRequest::SavedAs { pane, saved } => {
                self.adopt_saved_as((&pane, &saved), cx);
            },
            DocumentRequest::SaveGone { pane } => self.ask_to_recreate(&pane, window, cx),
            DocumentRequest::Saved { pane, text } => self.save_landed((&pane, &text), cx),
            DocumentRequest::SaveConflicted { pane } => self.save_conflicted(&pane, cx),
            DocumentRequest::RereadFailed { pane, reason } => self.refuse_save(&pane, reason, cx),
            DocumentRequest::StillGone { pane } => self.write_again(&pane, cx),
            DocumentRequest::SaveFailed { pane, reason } => self.save_refused(&pane, reason, cx),
            DocumentRequest::SaveAbandoned { pane } => {
                self.on_save_abandoned(&pane, window, cx);
            },
            DocumentRequest::CompareFailed { pane } => self.compare_failed(&pane),
            _ => {},
        }
    }

    fn write_again(
        &self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.source.native().editors().write_new(pane, cx);
    }

    fn save_landed(
        &self,
        (pane, text): (&PaneId, &store::DocumentText),
        cx: &mut Context<'_, Self>,
    ) {
        let editors = self.source.native().editors();
        editors.saved(pane, text, cx);
        editors.write_ended(pane, cx);
        if editors.is_writing(pane) {
            return;
        }
        let shown = editors.document_of(pane, cx);
        match shown.map(|document| document.read(cx).is_dirty(cx)) {
            Some(false) => return,
            Some(true) => {},
            None => send(&self.requests, ShellRequest::ResumeClosing),
        }
        self.abandon_save(pane);
    }

    fn save_refused(
        &mut self,
        pane: &PaneId,
        reason: String,
        cx: &mut Context<'_, Self>,
    ) {
        self.source.native().editors().write_ended(pane, cx);
        self.refuse_save(pane, reason, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::shell_state::seat::Seat;
    use crate::shell::shell_view::test_support::open_shell;

    fn failed(pane: PaneId) -> DocumentRequest {
        let reason = "disk full".to_owned();
        DocumentRequest::SaveFailed { pane, reason }
    }

    fn comparison_failed(pane: PaneId) -> DocumentRequest {
        DocumentRequest::CompareFailed { pane }
    }

    fn told_by(
        request: fn(PaneId) -> DocumentRequest,
        cx: &mut TestAppContext,
    ) -> usize {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.open_workspace_file((Seat::Main, "src/a.ts"), cx);
            let focused = shell.state.showing().and_then(layout::Tab::focused);
            let pane = focused.cloned().expect("the file pane has focus");
            let before = shell.notices.read(cx).len();
            shell.on_save_request(request(pane), window, cx);
            shell.notices.read(cx).len() - before
        })
    }

    #[gpui::test]
    fn a_failed_save_is_told_and_a_comparison_that_failed_is_not(cx: &mut TestAppContext) {
        assert_eq!(told_by(failed, cx), 1);
        assert_eq!(told_by(comparison_failed, cx), 0);
    }
}

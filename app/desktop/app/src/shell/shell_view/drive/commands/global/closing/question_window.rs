use gpui::Context;

use crate::shell::dialogs::prompt::unsaved::queue::close_queue::CloseQueue;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn quit_on_signal(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.dismiss_question();
        self.closes = CloseQueue::default();
        (self.ports.quit)(cx);
    }

    fn dismiss_question(&self) {
        let asking = self.closes.current().map(|_| self.closing_seat());
        let Some(parent) = asking.and_then(|seat| self.parent_of(seat)) else {
            return;
        };
        if let Err(error) = self.state.host().desktop().dismiss(parent) {
            tracing::warn!(%error, "the open question could not be ended");
        }
    }

    pub(super) fn raise_question(&self) {
        let asking = self.closes.current().map(|_| self.closing_seat());
        let Some(parent) = asking.and_then(|seat| self.parent_of(seat)) else {
            return;
        };
        if let Err(error) = self.state.host().desktop().raise(parent) {
            tracing::warn!(%error, "the open question could not be brought forward");
        }
    }
}

#[cfg(test)]
mod tests {
    use layout::Command;

    use crate::shell::shell_view::drive::commands::global::closing::test_support::{
        HOST_FILE, alerts_asked, open_over_files, typed_host_file,
    };

    #[gpui::test]
    fn a_signal_during_a_question_quits_without_an_answer_and_keeps_the_draft(
        cx: &mut gpui::TestAppContext
    ) {
        let (mut opened, _documents) = open_over_files(cx);
        let file = typed_host_file(&mut opened);
        let before = alerts_asked(&opened);
        let close = Command::ClosePane { pane: file };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![close], cx);
            shell.request_quit(cx);
            shell.quit_on_signal(cx);
        });
        assert_eq!(opened.quits.get(), 1, "no answer awaited");
        let dismissed = |call: &&webview::Call| matches!(call, webview::Call::DismissAlerts { .. });
        assert_eq!(opened.mock.calls().iter().filter(dismissed).count(), 1);
        opened.window.run_until_parked();
        assert_eq!(alerts_asked(&opened) - before, 1, "nothing more is asked");
        opened.window.cx.update(gpui::App::shutdown);
        let drafts = crate::system::test_support::memory_drafts(&opened.drafts);
        assert!(drafts.get(&editor::host_uri(HOST_FILE)).is_some());
    }
}

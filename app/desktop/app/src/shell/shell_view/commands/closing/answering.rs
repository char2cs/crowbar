use gpui::{Context, Window};
use layout::Command;
use protocol::PaneId;

use crate::panes::tracking::close_guard::{dirty_among, losing_nothing};
use crate::shell::dialogs::unsaved::close_choice::CloseChoice;
use crate::shell::dialogs::unsaved::close_step::CloseStep;
use crate::shell::dialogs::unsaved::closing::Closing;
use crate::shell::dialogs::unsaved::pending_close::PendingClose;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn choose_closing(
        &mut self,
        choice: CloseChoice,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pending) = self.closes.take() else {
            return cx.notify();
        };
        if choice == CloseChoice::Save {
            self.request_closing_saves(pending.dirty());
        }
        let step = pending.choose(choice, &self.state.dirty());
        self.advance(step, window, cx);
    }

    pub(crate) fn resume_closing(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pending) = self.closes.take() else {
            return;
        };
        let step = pending.settle(&self.state.dirty());
        self.advance(step, window, cx);
    }

    pub(crate) fn on_save_abandoned(
        &mut self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pending) = self.closes.take() else {
            return;
        };
        let step = pending.abandon(pane);
        self.advance(step, window, cx);
    }

    fn advance(
        &mut self,
        step: CloseStep<PendingClose>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match step {
            CloseStep::Run(closing) => self.run_closing(closing, window, cx),
            CloseStep::Wait(pending) => self.closes.hold(pending),
            CloseStep::Ask(pending) => self.ask_before_closing(pending, cx),
            CloseStep::Stop => self.ask_queued(window, cx),
        }
        cx.notify();
    }

    fn run_closing(
        &mut self,
        closing: Closing,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match closing {
            Closing::Panes(commands) | Closing::Departed(commands) => {
                self.state.apply(commands);
                self.refresh(cx);
            },
            Closing::Rescue(commands) => self.close_keeping_text(commands, cx),
            Closing::Window => {
                self.state.close_web_views();
                return window.remove_window();
            },
            Closing::Quit => return (self.ports.quit)(cx),
        }
        self.ask_queued(window, cx);
    }

    fn ask_queued(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(closing) = self.ask_next(cx) {
            self.run_closing(closing, window, cx);
        }
    }

    fn close_keeping_text(
        &mut self,
        commands: Vec<Command>,
        cx: &mut Context<'_, Self>,
    ) {
        let layout = self.state.layout();
        let unsaved = dirty_among(layout, &commands, &self.state.dirty());
        let editors = self.source.native().editors();
        let rescued = editors.rescue(&unsaved, cx);
        let closing = losing_nothing(layout, commands, (&unsaved, &rescued));
        let closed = closing.iter().flat_map(|command| layout.closed_by(command));
        editors.let_go(&closed.collect::<Vec<_>>());
        self.state.apply(closing);
        self.refresh(cx);
    }
}

#[cfg(test)]
mod tests {
    use super::super::test_support::{HOST_FILE, host_file, open};
    use super::super::test_support::{
        alerts_asked, answer, open_over_files, quit_saving, typed_host_file,
    };
    use super::super::test_support::{document, focus};
    use super::*;
    use crate::panes::editor::document_request::DocumentRequest;
    use crate::shell::shell_view::tests::{Opened, open_started_shell};
    use crate::test_support::FakeDocuments;

    fn typed_refused_file(opened: &mut Opened) -> PaneId {
        let pane = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.open_spec(Ok(host_file()), cx);
            let focused = shell.state.showing().and_then(layout::Tab::focused);
            focused.cloned().expect("the file pane has focus")
        });
        let read = DocumentRequest::Read {
            pane: pane.clone(),
            read: Ok("fn a() {}".to_owned()),
        };
        document(opened, read);
        focus(opened, &pane);
        opened.window.simulate_input("x");
        opened.window.run_until_parked();
        pane
    }

    #[gpui::test]
    fn a_refused_save_of_a_departed_chat_s_file_keeps_its_text_and_closes_it(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let file = typed_refused_file(&mut opened);
        opened.mock.press_button(2);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.close_departed((&["t1".to_owned()], &[]), cx);
        });
        opened.window.run_until_parked();
        assert!(!open(&opened, &file), "rescued and closed");
        let kept = crate::test_support::memory_drafts(&opened.drafts);
        let draft = kept.get(&editor::host_uri(HOST_FILE));
        assert!(draft.is_some_and(|draft| draft.detached), "{draft:?}");
    }

    fn dirtied_later(opened: &mut Opened) {
        let late = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.state.mark_dirty(late);
        });
    }

    fn quit_discarding_while_another_turns_unsaved((opened, _): (&mut Opened, &FakeDocuments)) {
        opened
            .shell
            .update(&mut opened.window, ShellView::request_quit);
        dirtied_later(opened);
        answer(opened, CloseChoice::Discard);
    }

    fn quit_saving_while_another_turns_unsaved((opened, documents): (&mut Opened, &FakeDocuments)) {
        quit_saving(opened);
        dirtied_later(opened);
        documents.finish_write(Ok(()));
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn work_that_turned_unsaved_after_the_question_is_asked_about_before_quitting(
        cx: &mut gpui::TestAppContext
    ) {
        let cases = [
            quit_discarding_while_another_turns_unsaved,
            quit_saving_while_another_turns_unsaved,
        ];
        for (case, quit) in cases.into_iter().enumerate() {
            let (mut opened, documents) = open_over_files(cx);
            documents.hold_writes();
            typed_host_file(&mut opened);
            let before = alerts_asked(&opened);
            quit((&mut opened, &documents));
            assert_eq!(opened.quits.get(), 0, "case {case}: not quit");
            assert_eq!(alerts_asked(&opened) - before, 2, "case {case}: asked");
        }
    }
}

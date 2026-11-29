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
    use super::super::test_support::{document, focus, open};
    use super::*;
    use crate::panes::editor::document_request::DocumentRequest;
    use crate::panes::kinds::pane_spec::PaneSpec;
    use crate::shell::shell_view::tests::{Opened, open_started_shell};

    const HOST_FILE: &str = "/etc/a.rs";

    fn typed_host_file(opened: &mut Opened) -> PaneId {
        let pane = opened.shell.update(&mut opened.window, |shell, cx| {
            let mut spec = PaneSpec::editor("t1", HOST_FILE).unwrap();
            let state = serde_json::json!({"path": HOST_FILE, "absolute": true});
            spec.state = protocol::PaneState::new(state).unwrap();
            shell.open_spec(Ok(spec), cx);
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
        let file = typed_host_file(&mut opened);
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
}

use gpui::{Context, Window};
use layout::Command;
use protocol::{PaneId, ShellFrame};

use crate::panes::editor::document_request::DocumentRequest;
use crate::panes::ide::tab_looks::tab_look;
use crate::panes::tracking::close_guard::{dirty_among, losing_nothing};
use crate::panes::tracking::titles::Titles;
use crate::shell::dialogs::unsaved::close_choice::CloseChoice;
use crate::shell::dialogs::unsaved::close_step::CloseStep;
use crate::shell::dialogs::unsaved::closing::Closing;
use crate::shell::dialogs::unsaved::pending_close::PendingClose;
use crate::shell::dialogs::unsaved::unsaved_dialog;
use crate::shell::inbox::request_queue::send;
use crate::shell::inbox::shell_request::ShellRequest;
use crate::shell::shell_view::ShellView;

pub(crate) fn names_of(
    panes: &[PaneId],
    known: (&layout::Layout, &Titles),
) -> Vec<String> {
    panes.iter().map(|pane| name_of(pane, known)).collect()
}

fn name_of(
    pane: &PaneId,
    (layout, titles): (&layout::Layout, &Titles),
) -> String {
    let title = titles.get(pane).map(|title| title.to_string());
    let Some(instance) = layout.pane(pane) else {
        return title.unwrap_or_else(|| pane.to_string());
    };
    tab_look(instance, title.as_deref()).label.to_string()
}

impl ShellView {
    pub(crate) fn apply_guarded(
        &mut self,
        commands: Vec<Command>,
        cx: &mut Context<'_, Self>,
    ) {
        self.guard(commands, Closing::Panes, cx);
    }

    pub(crate) fn guard(
        &mut self,
        commands: Vec<Command>,
        closing: fn(Vec<Command>) -> Closing,
        cx: &mut Context<'_, Self>,
    ) {
        let flags = self.state.dirty();
        let dirty = dirty_among(self.state.layout(), &commands, &flags);
        if dirty.is_empty() {
            self.state.apply(commands);
            self.refresh(cx);
            return;
        }
        self.ask_before_closing(PendingClose::new(closing(commands), dirty), cx);
    }

    pub(crate) fn allow_window_close(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let dirty = self.state.dirty().all();
        if dirty.is_empty() {
            self.state.close_web_views();
            return true;
        }
        if self.pending_close.is_none() {
            self.ask_before_closing(PendingClose::new(Closing::Window, dirty), cx);
        }
        false
    }

    fn ask_before_closing(
        &mut self,
        pending: PendingClose,
        cx: &mut Context<'_, Self>,
    ) {
        let names = names_of(pending.dirty(), (self.state.layout(), &self.state.titles()));
        self.pending_close = Some(pending);
        cx.notify();
        let request = unsaved_dialog::native_request(&names);
        let choice = |pressed| Some(ShellRequest::Closing(unsaved_dialog::choice_of(pressed)));
        self.ask_natively(request, choice);
    }

    pub(crate) fn choose_closing(
        &mut self,
        choice: CloseChoice,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pending) = self.pending_close.take() else {
            return cx.notify();
        };
        if choice == CloseChoice::Save {
            self.request_saves(pending.dirty());
        }
        let step = pending.choose(choice, &self.state.dirty());
        self.advance(step, window, cx);
    }

    pub(crate) fn resume_closing(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pending) = self.pending_close.take() else {
            return;
        };
        let step = pending.settle(&self.state.dirty());
        self.advance(step, window, cx);
    }

    fn advance(
        &mut self,
        step: CloseStep<PendingClose>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match step {
            CloseStep::Run(Closing::Panes(commands) | Closing::Departed(commands)) => {
                self.state.apply(commands);
                self.refresh(cx);
            },
            CloseStep::Run(Closing::Rescue(commands)) => self.close_keeping_text(commands, cx),
            CloseStep::Run(Closing::Window) => {
                self.state.close_web_views();
                window.remove_window();
            },
            CloseStep::Wait(pending) => self.pending_close = Some(pending),
            CloseStep::Stop => {},
        }
        cx.notify();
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

    pub(crate) fn request_saves(
        &self,
        panes: &[PaneId],
    ) {
        for pane in panes {
            self.request_save(pane);
        }
    }

    fn request_save(
        &self,
        pane: &PaneId,
    ) {
        if self.source.native().editors().contains(pane) {
            return send(
                &self.requests,
                ShellRequest::Document(DocumentRequest::Save { pane: pane.clone() }),
            );
        }
        if let Err(error) = self.state.host().send(pane, &ShellFrame::Save) {
            tracing::warn!(%error, %pane, "asking a pane to save failed");
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneTitle;

    use super::*;

    fn saves_asked(mock: &webview::MockPlatform) -> usize {
        let asks = |call: &&webview::Call| matches!(call, webview::Call::Eval { script, .. } if script.contains("pane.save"));
        mock.calls().iter().filter(asks).count()
    }

    #[gpui::test]
    fn ctrl_shift_s_asks_every_unsaved_pane_to_save(cx: &mut gpui::TestAppContext) {
        let mut opened = crate::shell::shell_view::tests::open_shell(cx);
        let pane = opened.pane.clone();
        opened
            .shell
            .update(&mut opened.window, |shell, _| shell.state.mark_dirty(pane));
        let before = saves_asked(&opened.mock);
        opened
            .window
            .simulate_keystrokes(&crate::shell::shell_view::test_support::keys_of(
                keymap::ShellCommand::SaveAll,
            ));
        opened.window.run_until_parked();
        assert_eq!(saves_asked(&opened.mock) - before, 1, "the dirty chat page");
    }

    fn web_views(opened: &mut crate::shell::shell_view::tests::Opened) -> usize {
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.state.host().web_view_count()
        })
    }

    #[gpui::test]
    fn a_window_allowed_to_close_has_destroyed_its_web_views(cx: &mut gpui::TestAppContext) {
        let mut opened = crate::shell::shell_view::tests::open_shell(cx);
        assert!(web_views(&mut opened) > 0, "the chat page");
        let allowed = opened
            .shell
            .update(&mut opened.window, ShellView::allow_window_close);
        assert!(allowed);
        assert_eq!(
            web_views(&mut opened),
            0,
            "gone while their parent window still exists"
        );
    }

    #[test]
    fn a_pane_is_named_as_its_tab_is_and_by_its_id_when_it_has_no_tab() {
        let mut layout = layout::Layout::default();
        let serials = crate::panes::kinds::serials::Serials::above(&layout);
        let params = crate::panes::kinds::core_panes::chat_params("c1").unwrap();
        let chat = (
            crate::panes::kinds::core_panes::chat_type().unwrap(),
            params,
        );
        let opened = crate::panes::kinds::pane_opener::open_view_commands;
        for command in opened(&layout, "", chat, &serials).unwrap() {
            layout.apply(command).unwrap();
        }
        let file =
            crate::panes::kinds::pane_spec::PaneSpec::editor("c1", "src/pricing.ts").unwrap();
        for command in file.open_in_chat(&layout, &serials).unwrap() {
            layout.apply(command).unwrap();
        }
        let editor = layout.tabs()[0].pane_ids()[1].clone();
        let titles = Titles::default();
        let (titled, gone) = (PaneId::new("p7").unwrap(), PaneId::new("p8").unwrap());
        titles.set(titled.clone(), PaneTitle::new("a.rs").unwrap());
        let names = names_of(&[editor, titled, gone], (&layout, &titles));
        assert_eq!(names, ["pricing.ts", "a.rs", "p8"]);
    }

    #[gpui::test]
    fn closing_a_chat_with_an_unsaved_file_in_its_ide_asks_first(cx: &mut gpui::TestAppContext) {
        let mut opened = crate::shell::shell_view::tests::open_shell(cx);
        let chat = opened.pane.clone();
        let close = Command::ClosePane { pane: chat.clone() };
        let file = opened.shell.update(&mut opened.window, |shell, cx| {
            let spec = crate::panes::kinds::pane_spec::PaneSpec::editor("t1", "src/a.rs").unwrap();
            shell.state.open_spec(spec.clone());
            let file = shell.state.document_pane(&spec).unwrap();
            shell.state.mark_dirty(file.clone());
            shell.apply_guarded(vec![close], cx);
            file
        });
        opened.shell.update(&mut opened.window, |shell, _| {
            assert!(shell.pending_close.is_some(), "the dialog is open");
            let kept = [&chat, &file].map(|pane| shell.state.layout().pane(pane).is_some());
            assert_eq!(kept, [true, true], "both panes still there");
        });
    }
}

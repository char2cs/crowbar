use gpui::{App, Context, Div, ParentElement, Styled, div};
use keymap::ShellCommand;

use crate::daemon::startup::startup_action::StartupAction;
use crate::daemon::startup::startup_command;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::layers::layer;

impl ShellView {
    pub(crate) fn gated(
        &self,
        cx: &App,
    ) -> bool {
        self.startup.read(cx).covers() || self.first_run.is_up()
    }

    pub(crate) fn covered(
        &self,
        cx: &App,
    ) -> bool {
        self.startup.read(cx).covers() || self.backend.crash.is_some()
    }

    pub(crate) fn withdraw_covered_save_as(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.covered(cx) {
            return;
        }
        let editors = self.source.native().editors();
        let hidden = self
            .name_prompt
            .take_if(|(pane, _)| editors.untitled_chat(pane).is_some());
        if let Some((pane, _)) = hidden {
            self.abandon_save(&pane);
            cx.notify();
        }
    }

    pub(crate) fn behind_gate(
        &self,
        command: ShellCommand,
        cx: &App,
    ) -> bool {
        let diagnostic = matches!(
            command,
            ShellCommand::OpenLog | ShellCommand::ExportDiagnostics
        );
        self.gated(cx) && !diagnostic
    }

    pub(crate) fn on_startup_command(
        &mut self,
        command: startup::Command,
        cx: &mut Context<'_, Self>,
    ) {
        match startup_command::action_for(command) {
            StartupAction::ShowLog => startup_command::open_log(&self.link),
            StartupAction::QuitApp => self.request_quit(cx),
            StartupAction::Nothing => {},
        }
    }

    pub(crate) fn dialog_layers(&self) -> Div {
        div()
            .absolute()
            .inset_0()
            .children(layer(self.new_thread.as_ref().map(|(modal, _)| modal)))
            .children(layer(self.pane_modal.as_ref().map(|(modal, _)| modal)))
            .children(layer(self.branch_import.as_ref()))
            .children(layer(self.remote_folders.as_ref()))
            .children(self.prompt_layer())
            .children(layer(self.name_prompt.as_ref().map(|(_, prompt)| prompt)))
            .children(layer(self.first_run.view()))
            .children(layer(self.folder_import.as_ref()))
            .children(layer(self.pairing.as_ref()))
            .children(layer(self.device_offer.as_ref()))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::inbox::request_queue::send;
    use crate::shell::inbox::shell_request::ShellRequest;
    use crate::shell::shell_view::test_support::{
        open_shell, open_shell_unsettled, open_started_shell,
    };

    fn diagnostics_and_a_tab_are_held(
        shell: &ShellView,
        cx: &App,
    ) -> [bool; 2] {
        [ShellCommand::OpenLog, ShellCommand::NewTab].map(|command| shell.behind_gate(command, cx))
    }

    #[gpui::test]
    fn a_gate_holds_every_command_but_the_diagnostics(cx: &mut TestAppContext) {
        let gated = open_shell_unsettled(cx);
        let held = gated
            .shell
            .read_with(&gated.window, diagnostics_and_a_tab_are_held);
        assert_eq!(held, [false, true]);
        let started = open_shell(cx);
        let held = started
            .shell
            .read_with(&started.window, diagnostics_and_a_tab_are_held);
        assert_eq!(held, [false, false]);
    }

    #[gpui::test]
    fn the_gate_s_quit_button_asks_about_unsaved_work_before_it_quits(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let pane = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.state.mark_dirty(pane);
            let quit = ShellRequest::Startup(startup::Command::Quit);
            send(&shell.requests, quit);
        });
        opened.window.run_until_parked();
        let asked = |call: &&webview::Call| matches!(call, webview::Call::AskAlert { .. });
        assert_eq!(opened.mock.calls().iter().filter(asked).count(), 1, "asked");
        assert_eq!(opened.quits.get(), 0, "and the dialog was cancelled");
    }
}

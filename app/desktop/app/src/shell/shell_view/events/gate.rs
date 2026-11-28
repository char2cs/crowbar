use gpui::{App, Div, ParentElement, Styled, div};
use keymap::ShellCommand;

use crate::shell::shell_view::{ShellView, layer};

impl ShellView {
    pub(crate) fn gated(
        &self,
        cx: &App,
    ) -> bool {
        self.startup.read(cx).covers() || self.first_run.is_up()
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

    pub(crate) fn dialog_layers(&self) -> Div {
        div()
            .absolute()
            .inset_0()
            .children(layer(self.new_thread.as_ref().map(|(modal, _)| modal)))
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
    use crate::shell::shell_view::tests::{open_shell, open_shell_unsettled};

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
}

use gpui::Context;
use keymap::{ExtensionCommand, Opens};
use layout::Command;
use protocol::{PaneId, Params};
use sidebar::{ExtensionPanel, Mode};

use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn run_extension_command(
        &mut self,
        command: &ExtensionCommand,
        cx: &mut Context<'_, Self>,
    ) {
        self.following_focus(cx, |this, cx| this.perform_extension_command(command, cx));
    }

    pub(crate) fn run_named_from(
        &mut self,
        sender: &PaneId,
        (name, params): (&str, Params),
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let opens = self.state.host().ide_tab_opened_by(name);
        let declared = self.keymap.extension_command(name).cloned();
        if opens.is_none() && declared.is_none() {
            return false;
        }
        let pane = sender.clone();
        self.apply_guarded(vec![Command::FocusPane { pane }], cx);
        match (opens, declared) {
            (Some(tab), _) => self.open_tab_from(sender, (&tab, params), cx),
            (None, Some(declared)) => self.run_extension_command(&declared, cx),
            (None, None) => {},
        }
        true
    }

    fn perform_extension_command(
        &mut self,
        command: &ExtensionCommand,
        cx: &mut Context<'_, Self>,
    ) {
        let covered_by_a_card = self.new_thread.is_some() || self.pane_modal.is_some();
        if self.gated(cx) || covered_by_a_card {
            return;
        }
        match &command.opens {
            Some(Opens::IdeTab(_)) => {
                self.open_extension_command(&command.id, Params::default(), cx);
            },
            Some(Opens::Sidebar(panel)) => self.show_sidebar_panel(&command.extension, panel, cx),
            None => self.post_extension_action(command),
        }
    }

    fn show_sidebar_panel(
        &self,
        extension: &str,
        panel: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let mode = Mode::Extension(ExtensionPanel::new(extension, panel));
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.choose_mode(mode, cx));
    }

    fn post_extension_action(
        &self,
        command: &ExtensionCommand,
    ) {
        if self
            .data
            .run_extension_command(&command.extension, &command.id)
        {
            return;
        }
        tracing::info!(command = %command.id, "no surface to run the command from");
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ExtensionCommand;

    use crate::panes::surface::kinds::core::core_panes::CHAT;
    use crate::shell::shell_view::test_support::{
        Opened, open_shell, panes_of, review_command, run_extension,
    };
    use crate::system::test_support::GIT_REVIEW;

    fn count(
        opened: &Opened,
        kind: &str,
    ) -> usize {
        opened
            .shell
            .read_with(&opened.window, |shell, _| panes_of(shell, kind).len())
    }

    #[gpui::test]
    fn an_ide_tab_command_opens_its_tab_once_and_a_command_with_no_core_target_opens_nothing(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell(cx);
        let plain = ExtensionCommand {
            opens: None,
            id: "git.sync".to_owned(),
            ..review_command()
        };
        run_extension(&mut opened, &plain);
        assert_eq!(count(&opened, GIT_REVIEW), 0, "an action opens no tab");
        for _ in 0..2 {
            run_extension(&mut opened, &review_command());
        }
        assert_eq!(count(&opened, GIT_REVIEW), 1, "one review tab");
        assert_eq!(count(&opened, CHAT), 1, "the chat stays");
    }
}

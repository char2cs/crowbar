use gpui::{Context, Window};
use keymap::ShellCommand;

use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(in crate::shell::shell_view::commands) fn new_thread_takes(
        &mut self,
        command: ShellCommand,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        if self.new_thread.is_none() {
            return false;
        }
        match command {
            ShellCommand::CloseTab => self.dismiss_new_thread(window, cx),
            ShellCommand::NewChat | ShellCommand::NewChatTerminal => {
                self.dismiss_new_thread(window, cx);
                return false;
            },
            ShellCommand::NewTab
            | ShellCommand::ReopenClosedTab
            | ShellCommand::NewTerminal
            | ShellCommand::NewBrowser
            | ShellCommand::NewFile
            | ShellCommand::OpenFile
            | ShellCommand::OpenReview
            | ShellCommand::ToggleConsole
            | ShellCommand::ToggleEditor
            | ShellCommand::FocusPaneLeft
            | ShellCommand::FocusPaneRight
            | ShellCommand::FocusPaneUp
            | ShellCommand::FocusPaneDown => {},
            _ => return false,
        }
        true
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use protocol::PaneId;

    use super::super::tests::with_modal;
    use crate::shell::shell_view::test_support::{in_modal, listed, run};
    use crate::shell::shell_view::tests::{Opened, PLACED};
    use crate::test_support::open_chat_beside;

    fn focused_pane(opened: &Opened) -> Option<PaneId> {
        opened.shell.read_with(&opened.window, |shell, _| {
            shell
                .state
                .showing()
                .and_then(layout::Tab::focused)
                .cloned()
        })
    }

    fn split_with_modal(cx: &mut TestAppContext) -> Opened {
        let mut opened = listed(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            open_chat_beside(&mut shell.state, "t2");
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            shell.refresh(cx);
        });
        run(&mut opened, ShellCommand::NewTab);
        opened
    }

    const BEHIND: [ShellCommand; 4] = [
        ShellCommand::FocusPaneLeft,
        ShellCommand::FocusPaneRight,
        ShellCommand::FocusPaneUp,
        ShellCommand::FocusPaneDown,
    ];

    #[gpui::test]
    fn focus_moves_do_not_reach_the_tab_behind_the_modal(cx: &mut TestAppContext) {
        let mut opened = split_with_modal(cx);
        let held = focused_pane(&opened);
        for command in BEHIND {
            run(&mut opened, command);
            assert_eq!(focused_pane(&opened), held, "{command:?}");
            assert!(in_modal(&opened).is_some(), "{command:?}");
        }
    }

    #[gpui::test]
    fn a_new_chat_command_leaves_the_modal_first(cx: &mut TestAppContext) {
        for command in [ShellCommand::NewChat, ShellCommand::NewChatTerminal] {
            let (mut opened, _) = with_modal(cx);
            run(&mut opened, command);
            assert_eq!(in_modal(&opened), None, "{command:?}");
        }
    }
}

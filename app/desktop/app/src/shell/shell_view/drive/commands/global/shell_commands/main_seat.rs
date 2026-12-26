use gpui::Window;
use keymap::ShellCommand;

use super::ShellView;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;
use crate::shell::shell_state::seat::Seat;

impl ShellView {
    pub(super) fn sent_to_main(
        &self,
        command: ShellCommand,
        window: &Window,
    ) -> bool {
        let modal = self.new_thread.is_some();
        let main_only = modal
            || matches!(
                command,
                ShellCommand::NewTab | ShellCommand::DismissNewThread
            );
        if !main_only || self.seat_of_window(window) == Seat::Main {
            return false;
        }
        send(&self.requests, ShellRequest::Command(Seat::Main, command));
        true
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Entity, TestAppContext, VisualTestContext};
    use keymap::ShellCommand;

    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::pips::test_support::{act_in, float, tabs, with_two_tabs};

    fn sent(
        shell: &Entity<ShellView>,
        from: &mut VisualTestContext,
        command: ShellCommand,
    ) -> bool {
        act_in(shell, from, |shell, window, _| {
            shell.sent_to_main(command, window)
        })
    }

    #[gpui::test]
    fn a_new_tab_asked_for_in_a_floating_window_is_handed_to_the_main_one(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        let cases = [
            (ShellCommand::NewTab, [true, false]),
            (ShellCommand::ToggleEditor, [false, false]),
        ];
        let shell = opened.shell.clone();
        for (command, expected) in cases {
            let handed = [&mut pip, &mut opened.window].map(|from| sent(&shell, from, command));
            assert_eq!(handed, expected, "{command:?}");
        }
    }
}

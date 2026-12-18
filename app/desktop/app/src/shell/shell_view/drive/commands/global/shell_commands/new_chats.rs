use gpui::{Context, Window};
use sidebar::{ActiveSpace as _, PaneFocus as _, Sink as _};

use store::DraftThread;

use crate::shell::inbox::signal::logged::emit;
use crate::shell::shell_view::drive::commands::global::shell_commands::ShellView;

mod new_chat_event;
use crate::panes::strip::tracking::focus::focused_chat::focused_chat;
use crate::panes::strip::tracking::focus::group_focus;
use new_chat_event::NewChatEvent;

impl ShellView {
    pub(super) fn new_chat(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if group_focus::ide_focused(self.state.layout(), &self.state.space()) {
            return self.show_ide_menu(cx);
        }
        self.new_chat_at_focus(window, cx);
    }

    pub(super) fn new_tab(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(project) = self.data.view().active_project() else {
            return emit(&NewChatEvent::NeedsProject);
        };
        self.new_thread(&project, window, cx);
    }

    pub(super) fn new_terminal_chat(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let terminal_ok = self.data.view().can_start_terminal_thread();
        if terminal_ok {
            return self.start_chat(sidebar::Command::NewTerminalThread);
        }
        self.new_chat_at_focus(window, cx);
    }

    fn new_chat_at_focus(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.data.drafts_new_threads() {
            return self.start_chat(sidebar::Command::NewChat);
        }
        let Some(project) = self.data.view().active_project() else {
            return emit(&NewChatEvent::NeedsProject);
        };
        let Some(home) = self.data.home_draft(&project) else {
            return;
        };
        let chat = focused_chat(self.state.layout(), &self.state.space());
        let owned = chat.and_then(|chat| self.data.chat_owned_folder(&chat));
        let folder = owned.filter(|owned| owned.space == home.space);
        let draft = DraftThread {
            folder: folder.map_or_else(String::new, |owned| owned.folder),
            ..home
        };
        self.open_new_thread(&draft, window, cx);
    }

    pub(super) fn start_chat(
        &self,
        create: fn(sidebar::ProjectId) -> sidebar::Command,
    ) {
        let Some(project) = self.data.view().active_project() else {
            return emit(&NewChatEvent::NeedsProject);
        };
        if let Err(error) = self.data.commands().dispatch(create(project)) {
            emit(&NewChatEvent::Refused { error: &error });
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use protocol::PaneId;

    use crate::panes::surface::kinds::core::core_panes::CHAT;
    use crate::shell::shell_view::test_support::panes_of;
    use crate::shell::shell_view::test_support::{Opened, open_shell};

    fn chats_after(
        opened: &mut Opened,
        command: ShellCommand,
    ) -> Vec<PaneId> {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_shell_command(command, window, cx);
            panes_of(shell, CHAT)
        })
    }

    #[gpui::test]
    fn a_new_chat_without_a_selected_project_leaves_the_tab_as_it_is(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        let before = shell.read_with(&opened.window, |shell, _| panes_of(shell, CHAT));
        for command in [ShellCommand::NewChat, ShellCommand::NewChatTerminal] {
            assert_eq!(chats_after(&mut opened, command), before, "{command:?}");
        }
    }
}

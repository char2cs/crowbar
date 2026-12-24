use gpui::{App, Context, WeakEntity, Window};
use sidebar::{ActiveSpace as _, PaneFocus as _, Sink as _};
use store::DraftThread;

use crate::shell::inbox::signal::logged::emit;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::drive::commands::global::shell_commands::ShellView;

use super::new_chat_event::NewChatEvent;
use crate::panes::strip::tracking::focus::focused_chat::chat_of_tab;
use crate::panes::strip::tracking::focus::group_focus;

impl ShellView {
    pub(super) fn new_chat(
        &mut self,
        (seat, window): (Seat, &mut Window),
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self.state.showing_in(seat);
        if shown.is_some_and(group_focus::ide_focused) {
            return self.show_ide_menu(seat, cx);
        }
        self.new_chat_at_focus((seat, window), cx);
    }

    pub(super) fn new_tab(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(project) = self.data.view(store::Follower::MAIN).active_project() else {
            return emit(&NewChatEvent::NeedsProject);
        };
        self.new_thread(&project, window, cx);
    }

    pub(super) fn new_terminal_chat(
        &mut self,
        (seat, window): (Seat, &mut Window),
        cx: &mut Context<'_, Self>,
    ) {
        let terminal_ok = self
            .data
            .view(store::Follower::MAIN)
            .can_start_terminal_thread();
        if terminal_ok {
            return self.start_chat(sidebar::Command::NewTerminalThread);
        }
        self.new_chat_at_focus((seat, window), cx);
    }

    fn new_chat_at_focus(
        &mut self,
        (seat, window): (Seat, &mut Window),
        cx: &mut Context<'_, Self>,
    ) {
        if !self.data.drafts_new_threads() {
            return self.start_chat(sidebar::Command::NewChat);
        }
        let Some(home) = self.draft_at_focus(seat) else {
            return;
        };
        if seat == Seat::Main {
            return self.open_new_thread(&home, window, cx);
        }
        self.open_new_thread_in_main(home, cx);
    }

    fn draft_at_focus(
        &self,
        seat: Seat,
    ) -> Option<DraftThread> {
        let Some(project) = self.data.view(store::Follower::MAIN).active_project() else {
            emit(&NewChatEvent::NeedsProject);
            return None;
        };
        let home = self.data.home_draft(&project)?;
        let shown = self.state.showing_in(seat);
        let chat = shown.and_then(|shown| chat_of_tab(self.state.layout(), shown));
        let owned = chat.and_then(|chat| self.data.chat_owned_folder(&chat));
        let folder = owned.filter(|owned| owned.space == home.space);
        Some(DraftThread {
            folder: folder.map_or_else(String::new, |owned| owned.folder),
            ..home
        })
    }

    fn open_new_thread_in_main(
        &mut self,
        draft: DraftThread,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.reveal(Seat::Main);
        let (main, shell) = (self.window_of_seat(Seat::Main), cx.entity().downgrade());
        cx.defer(move |cx| {
            let opened = main.update(cx, |_, window, cx| composed(&shell, &draft, window, cx));
            opened.unwrap_or_default();
        });
    }

    fn start_chat(
        &self,
        create: fn(sidebar::ProjectId) -> sidebar::Command,
    ) {
        let Some(project) = self.data.view(store::Follower::MAIN).active_project() else {
            return emit(&NewChatEvent::NeedsProject);
        };
        if let Err(error) = self
            .data
            .commands(store::Follower::MAIN)
            .dispatch(create(project))
        {
            emit(&NewChatEvent::Refused { error: &error });
        }
    }
}

fn composed(
    shell: &WeakEntity<ShellView>,
    draft: &DraftThread,
    window: &mut Window,
    cx: &mut App,
) {
    let told = shell.update(cx, |shell, cx| {
        shell.open_new_thread(draft, window, cx);
        shell.reveal_floating(cx);
    });
    told.unwrap_or_default();
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use protocol::PaneId;

    use crate::panes::surface::kinds::core::core_panes::CHAT;
    use crate::shell::shell_view::pips::test_support::{float, tabs, with_two_tabs};
    use crate::shell::shell_view::test_support::{Opened, open_shell};
    use crate::shell::shell_view::test_support::{SPACE, in_modal, keys_of, panes_of};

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

    #[gpui::test]
    fn a_new_chat_drafted_from_a_floating_window_opens_the_composer_in_the_main_one(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&[SPACE]);
            shell.data.sync_projects();
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        pip.simulate_keystrokes(&keys_of(ShellCommand::NewChat));
        pip.run_until_parked();
        assert!(in_modal(&opened).is_some(), "composing in the main window");
        assert!(
            opened.window.update(|window, _| window.is_window_active()),
            "the main window was raised"
        );
    }
}

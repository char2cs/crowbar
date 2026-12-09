mod stage;
#[cfg(test)]
mod test_support;

use gpui::{Context, Window};
use sidebar::{Command, ProjectId, Sink as _};
use store::DraftThread;
use ui::ToastKind;

use crate::shell::shell_view::ShellView;
use crate::shell::window::notice_key::NoticeKey;

impl ShellView {
    pub(crate) fn new_thread(
        &mut self,
        project: &ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let composes = self.data.drafts_new_threads();
        let draft = composes.then(|| self.data.home_draft(project)).flatten();
        if let Some(draft) = draft {
            return self.open_new_thread(&draft, window, cx);
        }
        self.create_thread(Command::NewThread(project.clone()), cx);
    }

    pub(crate) fn new_terminal_thread(
        &mut self,
        project: &ProjectId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let home = self.data.home_draft(project);
        let kept = home.and_then(|home| self.state.awaiting_composer(&home));
        if let Some(draft) = kept {
            return self.open_new_thread(&draft, window, cx);
        }
        self.create_thread(Command::ComposeThread(project.clone()), cx);
    }

    pub(crate) fn open_started_composers(&mut self) -> bool {
        let data = &self.data;
        self.state
            .open_sent_composers(&|chat| data.chat_started(chat))
    }

    fn create_thread(
        &mut self,
        create: Command,
        cx: &mut Context<'_, Self>,
    ) {
        if let Err(error) = self.data.commands(store::Follower::MAIN).dispatch(create) {
            let notice = (ToastKind::Error, error.to_string());
            self.show_notice(NoticeKey::Command, notice, cx);
        }
    }

    pub(crate) fn open_new_thread(
        &mut self,
        draft: &DraftThread,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.visits(&draft.project) {
            self.choose_space(&draft.project);
        }
        if self.state.layout().showing(&draft.project).is_none() {
            return self.compose_in_pane(draft, cx);
        }
        self.show_new_thread_modal(draft, window, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use protocol::{PaneFrame, PaneState, PaneTitle};

    use crate::panes::kinds::core_panes::chat_params;
    use crate::shell::shell_view::commands::new_thread::test_support::*;
    use crate::shell::shell_view::test_support::{
        OTHER, composer, in_modal, listed, run, tabs_of, tell_shell,
    };
    use crate::shell::shell_view::tests::{Opened, SPACE};

    #[gpui::test]
    fn command_t_creates_the_thread_and_shows_it_in_the_modal(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        terminal_first(&mut opened);
        run(&mut opened, ShellCommand::NewTab);
        assert_eq!(composer(&opened, SPACE), None, "nothing until it exists");
        send_the_ask(&mut opened, SPACE);
        created(&mut opened, (SPACE, "c9"));
        let (pane, params) = composer(&opened, SPACE).expect("a composer");
        assert_eq!(
            awaiting(&params),
            [Some("c9"), Some("first-message"), Some("modal")]
        );
        assert_eq!(params.get("workspaceId"), Some("p1-home"));
        assert_eq!(in_modal(&opened), Some(pane));
        let card = opened.window.debug_bounds("new-thread-card").unwrap();
        assert_eq!(card.size.height, gpui::px(480.0), "room for a terminal");
        created(&mut opened, (SPACE, "c10"));
        let (_, params) = composer(&opened, SPACE).unwrap();
        assert_eq!(params.get("threadId"), Some("c9"), "the first stays");
    }

    #[gpui::test]
    fn dismissing_keeps_the_chat_and_command_t_brings_it_back_without_creating_another(
        cx: &mut TestAppContext
    ) {
        let (mut opened, composing) = modal_with_a_terminal(cx);
        let held = composer(&opened, SPACE).unwrap();
        run(&mut opened, ShellCommand::DismissNewThread);
        assert_eq!(in_modal(&opened), None);
        assert_eq!(composer(&opened, SPACE), Some(held.clone()), "kept");
        run(&mut opened, ShellCommand::NewTab);
        assert_eq!(in_modal(&opened), Some(composing), "at once");
        assert_eq!(composer(&opened, SPACE), Some(held));
    }

    fn name_chat(
        opened: &mut Opened,
        title: &str,
    ) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            shell.data.list_chat((SPACE, "c9"), title);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn the_first_title_turns_the_composer_into_a_tab_and_closes_the_modal(cx: &mut TestAppContext) {
        let (mut opened, composing) = modal_with_a_terminal(cx);
        let shell = opened.shell.clone();
        for title in ["", "Fix the build"] {
            assert_eq!(tabs_of(&opened, SPACE), 1, "still composing");
            name_chat(&mut opened, title);
        }
        assert_eq!(composer(&opened, SPACE), None);
        assert_eq!(in_modal(&opened), None);
        assert_eq!(tabs_of(&opened, SPACE), 2);
        let shown = shell.read_with(&opened.window, |shell, _| {
            let params = shell.state.layout().pane(&composing).unwrap();
            (
                shell.state.showing().map(layout::Tab::pane_ids),
                params.params.clone(),
            )
        });
        assert_eq!(shown.0, Some(vec![composing]));
        assert_eq!(shown.1, chat_params("c9").unwrap(), "an ordinary chat tab");
    }

    #[gpui::test]
    fn a_composer_with_no_title_stays_a_composer_after_host_events(cx: &mut TestAppContext) {
        let (mut opened, composing) = modal_with_a_terminal(cx);
        let held = composer(&opened, SPACE).unwrap();
        let frames = [
            PaneFrame::SetTitle {
                title: PaneTitle::new("zsh").unwrap(),
            },
            PaneFrame::SetState {
                state: PaneState::new(serde_json::json!({"scroll": 1})).unwrap(),
            },
        ];
        for frame in frames {
            tell_shell(&mut opened, (&composing, frame));
        }
        assert_eq!(composer(&opened, SPACE), Some(held));
        assert_eq!(in_modal(&opened), Some(composing));
        assert_eq!(tabs_of(&opened, SPACE), 1);
    }

    #[gpui::test]
    fn opening_the_composers_chat_from_the_sidebar_moves_that_pane_into_a_tab(
        cx: &mut TestAppContext
    ) {
        let mut opened = empty_terminal_space(cx);
        created(&mut opened, (OTHER, "c9"));
        let (pane, _) = composer(&opened, OTHER).unwrap();
        let row = ::sidebar::Command::OpenRow(::sidebar::RowId::from("c9"));
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_sidebar_command(&row, window, cx);
        });
        opened.window.run_until_parked();
        assert_eq!(composer(&opened, OTHER), None);
        assert_eq!(tabs_of(&opened, OTHER), 1);
        let shown = shell.read_with(&opened.window, |shell, _| {
            shell.state.showing().map(layout::Tab::pane_ids)
        });
        assert_eq!(shown, Some(vec![pane]), "one pane, not two");
    }

    #[gpui::test]
    fn a_deleted_chat_discards_its_composer(cx: &mut TestAppContext) {
        let (mut opened, _) = modal_with_a_terminal(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.close_departed((&["c9".to_owned()], &[]), cx);
        });
        opened.window.run_until_parked();
        assert_eq!(composer(&opened, SPACE), None);
        assert_eq!(in_modal(&opened), None);
        assert_eq!(tabs_of(&opened, SPACE), 1, "the other chat stays");
    }
}

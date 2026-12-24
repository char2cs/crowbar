use gpui::{Context, Window};
use panehost::VisiblePane;
use sidebar::{Command, ProjectId, Sink as _};
use store::DraftThread;
use ui::ToastKind;

use crate::panes::surface::content::source::holes::{local_of, visible_panes};
use crate::shell::shell_view::ShellView;
use crate::shell::window::notice::notice_key::NoticeKey;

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

    pub(crate) fn open_started_composers(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let data = &self.data;
        let made = self
            .state
            .open_sent_composers(&|chat| data.chat_started(chat));
        for thread in &made {
            self.reveal_made(thread, cx);
        }
        !made.is_empty()
    }

    pub(crate) fn reveal_made(
        &self,
        thread: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let row = sidebar::RowId::from(thread);
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.reveal_row(&row, cx));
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
        if self.visits(&draft.space) {
            self.choose_space(&draft.space);
        }
        let draft = self.data.settled_draft(draft.clone());
        self.show_new_thread_modal(&draft, window, cx);
    }

    pub(crate) fn shown_panes(
        &self,
        area: webview::Bounds,
        cx: &Context<'_, Self>,
    ) -> Vec<VisiblePane> {
        let view = self.layout.read(cx);
        let mut shown = visible_panes(view.holes(local_of(area)), area, |at| view.header_room(at));
        shown.extend(self.sidebar_panel_pane(cx));
        let layout = self.state.layout();
        let docked = layout.showing(&self.state.space());
        shown.extend(
            self.source
                .native()
                .settings()
                .webviews
                .visible_in(layout, docked),
        );
        let modal = self.new_thread.as_ref().map(|(modal, _)| modal.read(cx));
        shown.extend(modal.map(|modal| modal.visible_card(self.pane_area.viewport)));
        let held = self.pane_modal.as_ref().map(|(modal, _)| modal.read(cx));
        shown.extend(held.map(|modal| modal.visible_card(self.pane_area.viewport)));
        shown
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext};
    use keymap::ShellCommand;
    use protocol::{PaneFrame, PaneId, PaneState, PaneTitle};
    use settings::{Key, Value, Write as _};

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::chat_params;
    use crate::shell::shell_view::test_support::Opened;
    use crate::shell::shell_view::test_support::{
        OTHER, SPACE, composer, empty_space, in_modal, listed, run, switch_to, tabs_of, tell_shell,
    };

    fn terminal_first(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            let backend = shell.settings_backend().expect("settings");
            let key = Key::new("chatIsDefaultPresentation");
            backend.set(&key, Value::Bool(false)).expect("stored");
        });
        opened.window.run_until_parked();
    }

    fn created(
        opened: &mut Opened,
        (space, chat): (&str, &str),
    ) {
        let draft = DraftThread {
            id: chat.into(),
            space: space.into(),
            folder: String::new(),
            parent: String::new(),
            mode: store::footer::Mode::New,
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(store::Outcome::ComposeChat(draft), window, cx);
        });
        opened.window.run_until_parked();
    }

    fn thread_rows(
        shell: &ShellView,
        space: &str,
    ) -> usize {
        let view = shell.data.view(store::Follower::MAIN);
        let tree = ::sidebar::ActiveSpace::tree(&view, &ProjectId::from(space));
        tree.rows
            .iter()
            .filter(|row| row.label == "New thread")
            .count()
    }

    fn rows_in(
        opened: &mut Opened,
        space: &str,
    ) -> usize {
        let sent = opened.streams.spawn(async {});
        opened.streams.block_on(sent).unwrap();
        opened.window.run_until_parked();
        opened
            .shell
            .read_with(&opened.window, |shell, _| thread_rows(shell, space))
    }

    fn press_new_thread(opened: &mut Opened) {
        let button = opened.window.debug_bounds("empty-new-thread");
        let button = button.expect("a New thread button");
        opened
            .window
            .simulate_click(button.center(), Modifiers::none());
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn the_sidebar_new_thread_in_a_space_with_no_tabs_opens_the_modal(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        assert_eq!(composer(&opened, OTHER), None);
        let new = ::sidebar::Command::NewThread(::sidebar::ProjectId::from(OTHER));
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_sidebar_command(&new, window, cx);
        });
        opened.window.run_until_parked();
        let (pane, params) = composer(&opened, OTHER).expect("a draft");
        assert!(params.get("threadId").unwrap().starts_with("draft-"));
        assert_eq!(params.get("folderId"), None);
        assert_eq!(in_modal(&opened), Some(pane));
        assert_eq!(tabs_of(&opened, OTHER), 0);
    }

    #[gpui::test]
    fn the_new_thread_button_of_an_empty_stage_opens_the_modal(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        press_new_thread(&mut opened);
        let (pane, _) = composer(&opened, OTHER).expect("a draft");
        assert_eq!(in_modal(&opened), Some(pane));
        assert!(opened.window.debug_bounds("new-thread-card").is_some());
    }

    #[gpui::test]
    fn with_chat_by_default_off_the_button_and_command_t_create_a_thread_at_once(
        cx: &mut TestAppContext
    ) {
        let mut opened = listed(cx);
        terminal_first(&mut opened);
        switch_to(&mut opened, OTHER);
        press_new_thread(&mut opened);
        assert_eq!(rows_in(&mut opened, OTHER), 1, "a thread was asked for");
        assert_eq!(in_modal(&opened), None);
        run(&mut opened, ShellCommand::NewTab);
        assert_eq!(rows_in(&mut opened, OTHER), 2, "and one more");
        assert_eq!(in_modal(&opened), None);
        assert_eq!(composer(&opened, OTHER), None);
    }

    #[gpui::test]
    fn a_draft_in_a_removed_folder_moves_to_its_space_and_says_so(cx: &mut TestAppContext) {
        let mut opened = crate::shell::shell_view::test_support::open_shell(cx);
        let draft = DraftThread {
            id: "draft-b".into(),
            space: OTHER.into(),
            folder: "gone".into(),
            parent: "c-parent".into(),
            mode: store::footer::Mode::New,
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(store::Outcome::OpenDraft(draft), window, cx);
        });
        opened.window.run_until_parked();
        let held = |opened: &Opened| composer(opened, OTHER).expect("a draft").1;
        assert_eq!(held(&opened).get("folderId"), Some("gone"), "not yet known");
        let notices = |opened: &Opened| {
            let read = |shell: &ShellView, cx: &gpui::App| shell.notices.read(cx).len();
            shell.read_with(&opened.window, read)
        };
        let before = notices(&opened);
        shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&[OTHER]);
            shell.move_drafts_out_of_gone_folders(cx);
        });
        opened.window.run_until_parked();
        let moved = held(&opened);
        assert_eq!(
            [moved.get("folderId"), moved.get("parentThreadId")],
            [None, None]
        );
        assert_eq!(moved.get("threadId"), Some("draft-b"), "the same draft");
        assert_eq!(notices(&opened), before + 1, "and says so");
    }

    #[gpui::test]
    fn a_folder_draft_with_no_tabs_opens_in_the_modal_for_its_folder(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let draft = DraftThread {
            id: "draft-b".into(),
            space: OTHER.into(),
            folder: "r".into(),
            parent: "c-parent".into(),
            mode: store::footer::Mode::New,
        };
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            shell.data.list_folder((OTHER, "r"));
        });
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(store::Outcome::OpenDraft(draft), window, cx);
        });
        opened.window.run_until_parked();
        let (pane, params) = composer(&opened, OTHER).unwrap();
        let read = |key| params.get(key);
        assert_eq!(
            [read("threadId"), read("folderId"), read("parentThreadId")],
            [Some("draft-b"), Some("r"), Some("c-parent")]
        );
        assert_eq!(in_modal(&opened), Some(pane));
        assert_eq!(tabs_of(&opened, OTHER), 0);
    }

    #[gpui::test]
    fn command_n_opens_the_modal_at_the_space_level_when_no_chat_is_open(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        run(&mut opened, ShellCommand::NewChat);
        let (pane, params) = composer(&opened, OTHER).expect("a draft");
        assert_eq!(params.get("folderId"), None);
        assert_eq!(in_modal(&opened), Some(pane));
    }

    #[gpui::test]
    fn command_alt_n_falls_back_to_the_modal_when_a_terminal_cannot_start(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        run(&mut opened, ShellCommand::NewChatTerminal);
        assert!(in_modal(&opened).is_some());
    }

    fn modal_with_a_thread(cx: &mut TestAppContext) -> (Opened, PaneId) {
        let mut opened = listed(cx);
        created(&mut opened, (SPACE, "c9"));
        let composing = in_modal(&opened).expect("the modal");
        (opened, composing)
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
        let (mut opened, composing) = modal_with_a_thread(cx);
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
        let (mut opened, composing) = modal_with_a_thread(cx);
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
        let mut opened = empty_space(cx);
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
        let (mut opened, _) = modal_with_a_thread(cx);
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

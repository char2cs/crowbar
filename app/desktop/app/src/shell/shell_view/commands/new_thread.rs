use gpui::{Context, Window};
use layoutview::EmptyStage;
use panehost::VisiblePane;
use sidebar::{Command, ProjectId, Sink as _};
use store::DraftThread;
use ui::ToastKind;

use crate::panes::content::holes::{local_of, visible_composer, visible_panes};
use crate::panes::kinds::composer_surface::ComposerSurface;
use crate::panes::kinds::core_panes::draft_of;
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

    pub(crate) fn empty_stage(&self) -> EmptyStage {
        let composed = self.state.stage_composer().is_some();
        if composed || self.data.drafts_new_threads() {
            return EmptyStage::Bare;
        }
        EmptyStage::NewThread
    }

    fn create_thread(
        &mut self,
        create: Command,
        cx: &mut Context<'_, Self>,
    ) {
        if let Err(error) = self.data.commands().dispatch(create) {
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

    pub(crate) fn welcome_composer(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let space = ProjectId::from(self.state.space().as_str());
        let composes = self.data.drafts_new_threads();
        let Some(draft) = self.data.home_draft(&space).filter(|_| composes) else {
            return;
        };
        self.state.compose(&draft, Some(ComposerSurface::Welcome));
        self.refresh(cx);
    }

    pub(crate) fn seat_composer(&mut self) -> Option<protocol::PaneId> {
        let empty = !self.first_run.is_up() && self.state.showing().is_none();
        if empty && self.data.drafts_new_threads() {
            self.compose_for_empty_stage();
        }
        let seated = self.state.stage_composer();
        seated.map(|composer| composer.pane_id.clone())
    }

    pub(crate) fn shown_panes(
        &self,
        area: webview::Bounds,
        cx: &Context<'_, Self>,
    ) -> Vec<VisiblePane> {
        let (chrome, _) = self.chrome(cx);
        let holes = self.layout.read(cx).holes(local_of(area));
        let mut shown = visible_panes(holes, area);
        let composer = self.state.stage_composer();
        shown.extend(composer.map(|held| visible_composer(held.pane_id.clone(), area, chrome)));
        shown.extend(self.sidebar_panel_pane(cx));
        shown.extend(
            self.source
                .native()
                .settings()
                .webviews
                .visible_in(self.state.layout(), &self.state.space()),
        );
        let modal = self.new_thread.as_ref().map(|(modal, _)| modal.read(cx));
        shown.extend(modal.map(|modal| modal.visible_card(self.pane_area.viewport)));
        let held = self.pane_modal.as_ref().map(|(modal, _)| modal.read(cx));
        shown.extend(held.map(|modal| modal.visible_card(self.pane_area.viewport)));
        shown
    }

    fn compose_in_pane(
        &mut self,
        draft: &DraftThread,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.compose(draft, None);
        self.refresh(cx);
    }

    fn compose_for_empty_stage(&mut self) {
        let space = self.state.space();
        let draft = match self.state.layout().composer(&space) {
            Some(held) if ComposerSurface::of(&held.params) != Some(ComposerSurface::Modal) => None,
            Some(held) => draft_of(&held.params),
            None => self.data.home_draft(&ProjectId::from(space.as_str())),
        };
        if let Some(draft) = draft {
            self.state.compose(&draft, None);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext};
    use keymap::ShellCommand;
    use protocol::{PaneFrame, PaneId, PaneState, PaneTitle, Params};
    use settings::{Key, Value, Write as _};

    use super::*;
    use crate::panes::kinds::core_panes::chat_params;
    use crate::shell::shell_view::test_support::{
        OTHER, composer, empty_space, in_modal, listed, register, run, shown_and_focused,
        switch_to, tabs_of, tell_shell,
    };
    use crate::shell::shell_view::test_support::{Opened, SPACE};

    fn surface(params: &Params) -> Option<&str> {
        params.get("surface")
    }

    #[gpui::test]
    fn a_space_with_no_tabs_shows_the_home_composer_with_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let (pane, params) = composer(&opened, OTHER).expect("a composer");
        let thread = params.get("threadId").unwrap();
        assert!(thread.starts_with("draft-"), "{thread}");
        assert_eq!(params.get("workspaceId"), Some("p2-home"));
        assert_eq!(surface(&params), None);
        register(&mut opened, &pane);
        assert_eq!(shown_and_focused(&mut opened, &pane), (true, true));
    }

    #[gpui::test]
    fn closing_the_last_tab_brings_the_composer_back_without_a_surface(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        let held = shell.update(&mut opened.window, |shell, cx| {
            let draft = shell.data.home_draft(&::sidebar::ProjectId::from(SPACE));
            let pane = shell
                .state
                .compose(&draft.unwrap(), Some(ComposerSurface::Modal));
            shell.refresh(cx);
            pane.unwrap()
        });
        let (_, in_modal) = composer(&opened, SPACE).unwrap();
        assert_eq!(surface(&in_modal), Some("modal"), "a tab is shown");
        shell.update(&mut opened.window, |shell, cx| {
            let tab = shell.state.showing().map(layout::Tab::id).unwrap();
            shell.apply_from_strip(&[layout::Command::CloseTab { tab }], cx);
        });
        opened.window.run_until_parked();
        assert_eq!(tabs_of(&opened, SPACE), 0);
        let (pane, params) = composer(&opened, SPACE).unwrap();
        assert_eq!((pane, surface(&params)), (held, None));
        assert_eq!(params.get("threadId"), in_modal.get("threadId"));
    }

    fn leave_by_press_and_come_back(opened: &mut Opened) {
        switch_to(opened, SPACE);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.keyboard.press();
            shell.state.keyboard.release();
            shell.refresh(cx);
        });
        switch_to(opened, OTHER);
    }

    #[gpui::test]
    fn switching_to_an_empty_space_puts_the_keyboard_in_its_composer(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let (pane, _) = composer(&opened, OTHER).unwrap();
        register(&mut opened, &pane);
        for visit in ["first", "again"] {
            leave_by_press_and_come_back(&mut opened);
            assert!(shown_and_focused(&mut opened, &pane).1, "{visit}");
        }
    }

    #[gpui::test]
    fn sidebar_new_thread_with_no_tabs_focuses_the_composer(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let (pane, _) = composer(&opened, OTHER).unwrap();
        register(&mut opened, &pane);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.state.keyboard.press();
            shell.state.keyboard.release();
            shell.refresh(cx);
        });
        assert!(!shown_and_focused(&mut opened, &pane).1, "the shell's");
        let new = ::sidebar::Command::NewThread(::sidebar::ProjectId::from(OTHER));
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_sidebar_command(&new, window, cx);
        });
        opened.window.run_until_parked();
        assert_eq!(
            composer(&opened, OTHER).map(|(held, _)| held),
            Some(pane.clone())
        );
        assert_eq!(tabs_of(&opened, OTHER), 0);
        assert!(shown_and_focused(&mut opened, &pane).1);
    }

    #[gpui::test]
    fn a_branch_draft_with_no_tabs_composes_for_its_workspace(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let draft = DraftThread {
            id: "draft-b".into(),
            project: OTHER.into(),
            repo: "r".into(),
            workspace: "w-branch".into(),
            parent: "c-parent".into(),
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(store::Outcome::OpenDraft(draft), window, cx);
        });
        opened.window.run_until_parked();
        let (_, params) = composer(&opened, OTHER).unwrap();
        let read = |key| params.get(key);
        assert_eq!(
            [read("threadId"), read("workspaceId"), read("parentId")],
            [Some("draft-b"), Some("w-branch"), Some("c-parent")]
        );
        assert_eq!(tabs_of(&opened, OTHER), 0);
    }

    fn terminal_first(opened: &mut Opened) {
        opened.space.prefer_terminal();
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
            project: space.into(),
            repo: String::new(),
            workspace: format!("{space}-home"),
            parent: String::new(),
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
        let view = shell.data.view();
        let tree = ::sidebar::ActiveSpace::tree(&view, &ProjectId::from(space));
        tree.rows
            .iter()
            .filter(|row| row.label == "New thread")
            .count()
    }

    fn send_the_ask(
        opened: &mut Opened,
        space: &str,
    ) {
        let sent = opened.streams.spawn(async {});
        opened.streams.block_on(sent).unwrap();
        opened.window.run_until_parked();
        let rows = opened
            .shell
            .read_with(&opened.window, |shell, _| thread_rows(shell, space));
        assert_eq!(rows, 1, "a thread was asked for");
    }

    fn modal_with_a_terminal(cx: &mut TestAppContext) -> (Opened, PaneId) {
        let mut opened = listed(cx);
        terminal_first(&mut opened);
        let chat = opened.pane.clone();
        register(&mut opened, &chat);
        run(&mut opened, ShellCommand::NewTab);
        created(&mut opened, (SPACE, "c9"));
        let composing = in_modal(&opened).expect("the modal");
        register(&mut opened, &composing);
        (opened, composing)
    }

    fn empty_terminal_space(cx: &mut TestAppContext) -> Opened {
        let mut opened = listed(cx);
        terminal_first(&mut opened);
        switch_to(&mut opened, OTHER);
        opened
    }

    fn press_new_thread(opened: &mut Opened) {
        let button = opened.window.debug_bounds("empty-new-thread");
        let button = button.expect("a New thread button");
        opened
            .window
            .simulate_click(button.center(), Modifiers::none());
        opened.window.run_until_parked();
    }

    fn awaiting(params: &Params) -> [Option<&str>; 3] {
        ["threadId", "awaiting", "surface"].map(|key| params.get(key))
    }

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
    fn the_empty_pane_offers_a_new_thread_button_and_creates_nothing_by_itself(
        cx: &mut TestAppContext
    ) {
        let mut opened = empty_terminal_space(cx);
        assert!(opened.window.debug_bounds("empty-new-thread").is_some());
        assert_eq!(composer(&opened, OTHER), None);
        let rows = opened
            .shell
            .read_with(&opened.window, |shell, _| thread_rows(shell, OTHER));
        assert_eq!(rows, 0);
    }

    fn chat_first_again(opened: &mut Opened) {
        opened.space.prefer_chat();
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            let backend = shell.settings_backend().expect("settings");
            let key = Key::new("chatIsDefaultPresentation");
            backend.set(&key, Value::Bool(true)).expect("stored");
        });
        opened.window.run_until_parked();
    }

    fn staged(opened: &mut Opened) -> (Option<PaneId>, bool) {
        let offered = opened.window.debug_bounds("empty-new-thread").is_some();
        let seated = opened.shell.read_with(&opened.window, |shell, _| {
            let composer = shell.state.stage_composer();
            composer.map(|held| held.pane_id.clone())
        });
        (seated, offered)
    }

    #[gpui::test]
    fn turning_chat_by_default_off_takes_a_seated_composer_off_the_stage(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let (pane, params) = composer(&opened, OTHER).expect("a composer");
        register(&mut opened, &pane);
        terminal_first(&mut opened);
        assert_eq!(staged(&mut opened), (None, true), "the button instead");
        assert!(!shown_and_focused(&mut opened, &pane).0, "not drawn");
        assert_eq!(
            composer(&opened, OTHER),
            Some((pane.clone(), params)),
            "kept"
        );
        chat_first_again(&mut opened);
        assert_eq!(staged(&mut opened), (Some(pane), false), "the same one");
    }

    #[gpui::test]
    fn pressing_it_shows_the_terminal_in_the_pane(cx: &mut TestAppContext) {
        let mut opened = empty_terminal_space(cx);
        press_new_thread(&mut opened);
        send_the_ask(&mut opened, OTHER);
        created(&mut opened, (OTHER, "c9"));
        let (pane, params) = composer(&opened, OTHER).expect("a composer");
        assert_eq!(awaiting(&params), [Some("c9"), Some("first-message"), None]);
        assert_eq!(in_modal(&opened), None, "in the pane");
        register(&mut opened, &pane);
        assert!(shown_and_focused(&mut opened, &pane).1, "the keyboard");
        assert_eq!(opened.window.debug_bounds("empty-new-thread"), None);
    }

    #[gpui::test]
    fn the_button_brings_a_dismissed_terminal_back_into_the_pane(cx: &mut TestAppContext) {
        let (mut opened, composing) = modal_with_a_terminal(cx);
        run(&mut opened, ShellCommand::DismissNewThread);
        let shell = opened.shell.clone();
        let chat = layout::Command::ClosePane {
            pane: opened.pane.clone(),
        };
        shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![chat], cx);
        });
        opened.window.run_until_parked();
        assert_eq!(tabs_of(&opened, SPACE), 0);
        let (_, params) = composer(&opened, SPACE).unwrap();
        assert_eq!(params.get("surface"), Some("modal"), "not drawn");
        press_new_thread(&mut opened);
        let (pane, params) = composer(&opened, SPACE).unwrap();
        assert_eq!(pane, composing);
        assert_eq!(awaiting(&params), [Some("c9"), Some("first-message"), None]);
        assert_eq!(opened.window.debug_bounds("empty-new-thread"), None);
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

    #[gpui::test]
    fn first_run_asks_for_no_composer(cx: &mut TestAppContext) {
        let mut opened = empty_terminal_space(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, ShellView::welcome_composer);
        opened.window.run_until_parked();
        assert_eq!(composer(&opened, OTHER), None);
        let rows = shell.read_with(&opened.window, |shell, _| thread_rows(shell, OTHER));
        assert_eq!(rows, 0);
    }

    #[gpui::test]
    fn the_welcome_composer_carries_the_welcome_surface(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let (seated, _) = composer(&opened, OTHER).unwrap();
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, ShellView::welcome_composer);
        opened.window.run_until_parked();
        let (pane, params) = composer(&opened, OTHER).unwrap();
        assert_eq!((pane, surface(&params)), (seated, Some("welcome")));
    }
}

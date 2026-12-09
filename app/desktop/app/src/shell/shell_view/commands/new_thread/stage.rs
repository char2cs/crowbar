use gpui::Context;
use layoutview::EmptyStage;
use panehost::VisiblePane;
use sidebar::ProjectId;
use store::DraftThread;

use crate::panes::content::holes::{local_of, visible_composer, visible_panes};
use crate::panes::kinds::composer_surface::ComposerSurface;
use crate::panes::kinds::core_panes::draft_of;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn empty_stage(&self) -> EmptyStage {
        let composed = self.state.stage_composer().is_some();
        if composed || self.data.drafts_new_threads() {
            return EmptyStage::Bare;
        }
        EmptyStage::NewThread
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
        let empty = !self.first_run.is_up() && self.state.docked_showing().is_none();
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
        let view = self.layout.read(cx);
        let mut shown = visible_panes(view.holes(local_of(area)), area, |at| view.header_room(at));
        let composer = self.state.stage_composer();
        shown.extend(composer.map(|held| visible_composer(held.pane_id.clone(), area, chrome)));
        let modal = self.new_thread.as_ref().map(|(modal, _)| modal.read(cx));
        shown.extend(modal.map(|modal| modal.visible_card(self.pane_area.viewport)));
        shown
    }

    pub(super) fn compose_in_pane(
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
    use protocol::PaneId;
    use settings::{Key, Value, Write as _};

    use super::*;
    use crate::shell::shell_view::commands::new_thread::test_support::*;
    use crate::shell::shell_view::test_support::{
        OTHER, composer, empty_space, in_modal, listed, register, run, shown_and_focused,
        switch_to, tabs_of,
    };
    use crate::shell::shell_view::tests::{Opened, SPACE};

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

    fn press_new_thread(opened: &mut Opened) {
        let button = opened.window.debug_bounds("empty-new-thread");
        let button = button.expect("a New thread button");
        opened
            .window
            .simulate_click(button.center(), Modifiers::none());
        opened.window.run_until_parked();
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

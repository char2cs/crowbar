use gpui::{App, AppContext as _, Context, FocusHandle, Window};
use keymap::ShellCommand;
use protocol::{CommandId, PaneId};
use store::DraftThread;

use crate::panes::kinds::composer_surface::ComposerSurface;
use crate::shell::dialogs::new_thread_event::NewThreadEvent;
use crate::shell::dialogs::new_thread_modal::NewThreadModal;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(super) fn show_new_thread_modal(
        &mut self,
        draft: &DraftThread,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pane) = self.state.compose(draft, Some(ComposerSurface::Modal)) else {
            return;
        };
        let back = self.keyboard_before_modal(window, cx);
        let modal = cx.new(|_| NewThreadModal::new(pane, &draft.id).returning_to(back));
        let heard = cx.subscribe_in(
            &modal,
            window,
            |this, _, event: &NewThreadEvent, window, cx| match event {
                NewThreadEvent::Dismiss => this.dismiss_new_thread(window, cx),
            },
        );
        self.new_thread = Some((modal, heard));
        window.focus(&self.focus, cx);
        self.refresh(cx);
    }

    fn keyboard_before_modal(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<FocusHandle> {
        match &self.new_thread {
            Some((modal, _)) => modal.read(cx).back().cloned(),
            None => window.focused(cx),
        }
    }

    pub(crate) fn new_thread_pane<'a>(
        &self,
        cx: &'a App,
    ) -> Option<&'a PaneId> {
        let (modal, _) = self.new_thread.as_ref()?;
        Some(modal.read(cx).pane())
    }

    pub(crate) fn other_modal_open(
        &self,
        cx: &App,
    ) -> bool {
        self.startup.read(cx).covers()
            || self.branch_import.is_some()
            || self.remote_folders.is_some()
            || self.folder_import.is_some()
            || self.file_prompt.is_some()
            || self.name_prompt.is_some()
            || self.pairing.is_some()
            || self.device_offer.is_some()
            || self.first_run.is_up()
            || self.backend.crash.is_some()
    }

    pub(crate) fn dismiss_modal(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.dismiss_new_thread(window, cx);
        self.dismiss_pane_modal(window, cx);
    }

    pub(crate) fn dismiss_new_thread(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((modal, _)) = self.new_thread.take() else {
            return;
        };
        if let Some(back) = modal.read(cx).back().cloned() {
            window.focus(&back, cx);
        }
        self.state.give_keyboard_to_pane();
        self.refresh(cx);
    }

    pub(crate) fn fit_new_thread(
        &mut self,
        wanted: &[(PaneId, u32)],
        cx: &mut Context<'_, Self>,
    ) {
        let Some((modal, _)) = &self.new_thread else {
            return;
        };
        let own = modal.read(cx).pane();
        let Some((_, height)) = wanted.iter().rfind(|(pane, _)| pane == own) else {
            return;
        };
        if modal.update(cx, |modal, cx| modal.fit(*height, cx)) {
            self.refresh(cx);
        }
    }

    pub(crate) fn drop_stale_new_thread(
        &mut self,
        cx: &App,
    ) {
        let Some(pane) = self.new_thread_pane(cx) else {
            return;
        };
        let space = self.state.space();
        let mut composers = self.state.layout().composers();
        let own = composers.any(|(at, held)| at.as_str() == space && held.pane_id == *pane);
        if !own || self.state.showing().is_none() {
            self.new_thread = None;
        }
    }

    pub(super) fn new_thread_takes(
        &mut self,
        command: ShellCommand,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        if self.new_thread.is_none() && self.pane_modal.is_none() {
            return false;
        }
        match command {
            ShellCommand::CloseTab => self.dismiss_modal(window, cx),
            ShellCommand::NewChat | ShellCommand::NewChatTerminal => {
                self.dismiss_modal(window, cx);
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

    pub(crate) fn may_ask(
        &self,
        (sender, command): &(PaneId, CommandId),
        cx: &App,
    ) -> bool {
        let dismisses =
            ShellCommand::parse(command.as_str()) == Some(ShellCommand::DismissNewThread);
        let own =
            self.new_thread_pane(cx) == Some(sender) || self.pane_modal_pane(cx) == Some(sender);
        !dismisses || own
    }

    pub(crate) fn spared_pane(
        &self,
        cx: &App,
    ) -> Option<PaneId> {
        let pane = self
            .new_thread_pane(cx)
            .or_else(|| self.pane_modal_pane(cx))?;
        (!self.other_modal_open(cx)).then(|| pane.clone())
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use protocol::{CommandId, PaneFrame, PaneId};
    use store::DraftThread;
    use webview::{Call, Visibility};

    use super::*;
    use crate::panes::kinds::core_panes::chat_params;
    use crate::shell::dialogs::new_thread_modal::card_bounds;
    use crate::shell::shell_view::test_support::{
        OTHER, composer, empty_space, in_modal, listed, register, run, shown_and_focused,
        switch_to, tabs_of, tell_shell, view_of, visibility_of,
    };
    use crate::shell::shell_view::test_support::{Opened, PLACED, SPACE, pictured};
    use crate::shell::window::pixels;
    use crate::test_support::open_chat_beside;

    fn visibility(
        opened: &mut Opened,
        pane: &PaneId,
    ) -> Option<Visibility> {
        let view = view_of(opened, pane);
        let calls = opened.mock.calls();
        let mut latest_first = calls.iter().rev();
        latest_first.find_map(|call| visibility_of(call, view))
    }

    fn bounds_of(
        call: &Call,
        view: webview::Id,
    ) -> Option<webview::Bounds> {
        match call {
            Call::Create { id, bounds, .. } => (*id == view).then_some(*bounds),
            Call::Place { id, placement } => (*id == view).then_some(placement.clip),
            _ => None,
        }
    }

    fn placed_at(
        opened: &mut Opened,
        pane: &PaneId,
    ) -> Option<webview::Bounds> {
        let view = view_of(opened, pane);
        let calls = opened.mock.calls();
        let mut latest_first = calls.iter().rev();
        latest_first.find_map(|call| bounds_of(call, view))
    }

    fn counts(opened: &Opened) -> (usize, usize) {
        let panes = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.layout().pane_count());
        (panes, tabs_of(opened, SPACE))
    }

    fn with_modal(cx: &mut TestAppContext) -> (Opened, PaneId) {
        let mut opened = listed(cx);
        let chat = opened.pane.clone();
        register(&mut opened, &chat);
        run(&mut opened, ShellCommand::NewTab);
        let composing = in_modal(&opened).expect("the modal");
        register(&mut opened, &composing);
        (opened, composing)
    }

    #[gpui::test]
    fn command_t_opens_the_modal_and_hides_the_chat_page_behind_it(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        let (pane, params) = composer(&opened, SPACE).unwrap();
        assert_eq!((&pane, params.get("surface")), (&composing, Some("modal")));
        assert_eq!(params.get("workspaceId"), Some("p1-home"));
        assert_eq!(shown_and_focused(&mut opened, &composing), (true, true));
        let chat = opened.pane.clone();
        pictured(&mut opened);
        assert_eq!(visibility(&mut opened, &chat), Some(Visibility::Covered));
        let window = opened.window.update(|window, _| window.viewport_size());
        let card = pixels::to_bounds(card_bounds(window, "draft-1", 0));
        assert_eq!(placed_at(&mut opened, &composing), Some(card));
        let before = counts(&opened);
        run(&mut opened, ShellCommand::NewTerminal);
        run(&mut opened, ShellCommand::NewTab);
        assert_eq!(counts(&opened), before, "ignored while it is up");
        assert_eq!(in_modal(&opened), Some(composing));
    }

    #[gpui::test]
    fn the_card_grows_to_what_its_own_page_asks_for(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        let window = opened.window.update(|window, _| window.viewport_size());
        let card = |wanted| pixels::to_bounds(card_bounds(window, "draft-1", wanted));
        let asks = || PaneFrame::SetHeight { height: 420 };
        let chat = opened.pane.clone();
        tell_shell(&mut opened, (&chat, asks()));
        assert_eq!(
            placed_at(&mut opened, &composing),
            Some(card(0)),
            "not its own"
        );
        tell_shell(&mut opened, (&composing, asks()));
        assert_eq!(placed_at(&mut opened, &composing), Some(card(420)));
        assert_ne!(card(420), card(0), "the window has the room");
    }

    #[gpui::test]
    fn a_dialog_over_the_modal_covers_its_page_until_it_closes(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.show_pairing(window, cx);
            assert!(shell.pairing.is_some(), "pairing opened");
        });
        opened.window.run_until_parked();
        pictured(&mut opened);
        assert_eq!(
            visibility(&mut opened, &composing),
            Some(Visibility::Covered)
        );
        shell.update(&mut opened.window, |shell, cx| {
            shell.pairing = None;
            cx.notify();
        });
        opened.window.run_until_parked();
        assert_eq!(visibility(&mut opened, &composing), Some(Visibility::Shown));
    }

    #[gpui::test]
    fn dismissing_keeps_the_draft_and_command_t_brings_the_same_pane_back(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        let held = composer(&opened, SPACE).unwrap();
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let (modal, _) = shell.new_thread.as_ref().unwrap();
            modal
                .clone()
                .update(cx, |_, cx| cx.emit(NewThreadEvent::Dismiss));
        });
        opened.window.run_until_parked();
        assert_eq!(in_modal(&opened), None);
        assert_eq!(composer(&opened, SPACE), Some(held.clone()), "kept");
        assert_eq!(
            visibility(&mut opened, &composing),
            Some(Visibility::Hidden)
        );
        let chat = opened.pane.clone();
        assert_eq!(shown_and_focused(&mut opened, &chat), (true, true));
        run(&mut opened, ShellCommand::NewTab);
        assert_eq!(in_modal(&opened), Some(composing));
        assert_eq!(composer(&opened, SPACE), Some(held));
    }

    #[gpui::test]
    fn sending_from_the_modal_opens_a_tab_with_that_pane_and_closes_the_modal(
        cx: &mut TestAppContext
    ) {
        let (mut opened, composing) = with_modal(cx);
        let sent = PaneFrame::SetParams {
            params: chat_params("c9").unwrap(),
        };
        tell_shell(&mut opened, (&composing, sent));
        assert_eq!(in_modal(&opened), None);
        assert_eq!(composer(&opened, SPACE), None);
        assert_eq!(tabs_of(&opened, SPACE), 2);
        let shown = opened.shell.read_with(&opened.window, |shell, _| {
            shell.state.showing().map(layout::Tab::pane_ids)
        });
        assert_eq!(shown, Some(vec![composing.clone()]));
        assert_eq!(shown_and_focused(&mut opened, &composing), (true, true));
    }

    #[gpui::test]
    fn a_send_that_finishes_after_a_dismiss_still_opens_its_tab(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        run(&mut opened, ShellCommand::DismissNewThread);
        assert_eq!(in_modal(&opened), None);
        let sent = PaneFrame::SetParams {
            params: chat_params("c9").unwrap(),
        };
        tell_shell(&mut opened, (&composing, sent));
        assert_eq!(composer(&opened, SPACE), None);
        assert_eq!(tabs_of(&opened, SPACE), 2);
        assert_eq!(shown_and_focused(&mut opened, &composing), (true, true));
    }

    #[gpui::test]
    fn command_w_in_the_modal_dismisses_it_and_closes_no_tab(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            open_chat_beside(&mut shell.state, "t2");
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            shell.refresh(cx);
        });
        run(&mut opened, ShellCommand::NewTab);
        let before = counts(&opened);
        run(&mut opened, ShellCommand::CloseTab);
        assert_eq!(in_modal(&opened), None);
        assert_eq!(counts(&opened), before, "nothing closed");
    }

    #[gpui::test]
    fn a_dismiss_from_a_page_outside_the_modal_does_nothing(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        let dismiss = || PaneFrame::RunCommand {
            command: CommandId::new("newThread.dismiss").unwrap(),
        };
        let chat = opened.pane.clone();
        tell_shell(&mut opened, (&chat, dismiss()));
        assert_eq!(in_modal(&opened), Some(composing.clone()), "not its own");
        tell_shell(&mut opened, (&composing, dismiss()));
        assert_eq!(in_modal(&opened), None);
    }

    #[gpui::test]
    fn command_t_with_no_tabs_focuses_the_composer_in_the_pane(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let (pane, _) = composer(&opened, OTHER).unwrap();
        register(&mut opened, &pane);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.state.keyboard.press();
            shell.state.keyboard.release();
            shell.refresh(cx);
        });
        run(&mut opened, ShellCommand::NewTab);
        assert_eq!(in_modal(&opened), None);
        assert_eq!(tabs_of(&opened, OTHER), 0);
        assert_eq!(shown_and_focused(&mut opened, &pane), (true, true));
    }

    #[gpui::test]
    fn a_draft_from_the_data_layer_opens_in_the_modal_until_its_space_is_left(
        cx: &mut TestAppContext
    ) {
        let mut opened = listed(cx);
        let draft = DraftThread {
            id: "draft-b".into(),
            project: SPACE.into(),
            repo: "r".into(),
            workspace: "w-branch".into(),
            parent: "c-parent".into(),
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(store::Outcome::OpenDraft(draft), window, cx);
        });
        opened.window.run_until_parked();
        let (pane, params) = composer(&opened, SPACE).unwrap();
        assert_eq!(params.get("workspaceId"), Some("w-branch"));
        assert_eq!(in_modal(&opened), Some(pane));
        assert_eq!(tabs_of(&opened, SPACE), 1, "no draft tab");
        switch_to(&mut opened, OTHER);
        assert_eq!(in_modal(&opened), None);
    }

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

    fn modal_borrows_the_keys_of(
        cx: &mut TestAppContext,
        open: fn(&mut ShellView, &mut Window, &mut Context<'_, ShellView>),
    ) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, open);
        opened.window.run_until_parked();
        let focused = |opened: &mut Opened| opened.window.update(|window, cx| window.focused(cx));
        let pane_keys = focused(&mut opened);
        let shell_keys = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.focus.clone());
        assert_ne!(pane_keys.as_ref(), Some(&shell_keys), "the pane's");
        run(&mut opened, ShellCommand::NewTab);
        assert!(in_modal(&opened).is_some());
        assert_eq!(focused(&mut opened).as_ref(), Some(&shell_keys));
        run(&mut opened, ShellCommand::DismissNewThread);
        assert_eq!(focused(&mut opened), pane_keys);
    }

    #[gpui::test]
    fn the_modal_takes_the_keys_from_a_native_pane_and_dismissing_returns_them(
        cx: &mut TestAppContext
    ) {
        modal_borrows_the_keys_of(cx, ShellView::new_terminal);
    }

    #[gpui::test]
    fn the_modal_takes_the_keys_from_a_settings_tab_and_dismissing_returns_them(
        cx: &mut TestAppContext
    ) {
        modal_borrows_the_keys_of(cx, ShellView::show_settings);
    }

    #[gpui::test]
    fn closing_the_tab_with_the_modal_up_keeps_the_settings_tab_behind_it(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, ShellView::show_settings);
        opened.window.run_until_parked();
        let before = tabs_of(&opened, SPACE);
        run(&mut opened, ShellCommand::NewTab);
        assert!(in_modal(&opened).is_some());
        run(&mut opened, ShellCommand::CloseTab);
        assert_eq!(in_modal(&opened), None);
        assert_eq!(tabs_of(&opened, SPACE), before);
        run(&mut opened, ShellCommand::CloseTab);
        assert_eq!(tabs_of(&opened, SPACE), before - 1);
    }
}

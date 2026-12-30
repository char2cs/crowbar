use gpui::{Context, Window};
use panehost::IdeTab;
use protocol::{ExtensionId, PaneId, Params};

use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::drive::commands::pane::pane_commands::ShellView;

impl ShellView {
    pub(crate) fn open_extension_command(
        &mut self,
        command: &str,
        extra: Params,
        cx: &mut Context<'_, Self>,
    ) {
        let from = self.state.showing().and_then(|tab| tab.focused().cloned());
        let tab = self.state.host().ide_tab_opened_by(command);
        let (Some(from), Some(tab)) = (from, tab) else {
            tracing::info!(command, "no tab to open, or no pane to open it from");
            return;
        };
        self.open_tab_from(&from, (&tab, extra), cx);
    }

    pub(crate) fn run_follow_up(
        &mut self,
        outcome: store::Outcome,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let store::Outcome::AskedFrom { origin, then } = outcome {
            return self.run_asked_from(&origin, *then, (window, cx));
        }
        let seat = self.state.seat();
        let shown = self.state.showing();
        let from = shown.and_then(|tab| tab.focused().cloned());
        self.run_follow_up_at((seat, from), outcome, cx);
    }

    pub(crate) fn run_asked_from(
        &mut self,
        origin: &store::Origin,
        outcome: store::Outcome,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        match outcome {
            store::Outcome::OpenIdeTab { .. }
            | store::Outcome::ShowPanel(_)
            | store::Outcome::RevealFolder(_) => {
                let place = self.place_of(origin);
                self.run_follow_up_at(place, outcome, cx);
            },
            other => self.on_data_outcome(other, window, cx),
        }
    }

    fn run_follow_up_at(
        &mut self,
        (seat, from): (Seat, Option<PaneId>),
        outcome: store::Outcome,
        cx: &mut Context<'_, Self>,
    ) {
        match outcome {
            store::Outcome::OpenIdeTab {
                extension,
                tab,
                params,
            } => {
                let found = self.followed_tab((&extension, &tab), params);
                self.open_followed_tab(from, found, cx);
            },
            store::Outcome::ShowPanel(panel) => self.show_followed_panel((seat, panel), cx),
            store::Outcome::EnterFolder(folder) => {
                self.enter_folder(&folder, cx);
                self.reveal_in_sidebar(&folder, cx);
            },
            store::Outcome::RevealFolder(folder) => {
                self.reveal_followed_folder((seat, &folder), cx);
            },
            _ => {},
        }
    }

    fn show_followed_panel(
        &mut self,
        (seat, panel): (Seat, sidebar::ExtensionPanel),
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar_of(seat).update(cx, |sidebar, cx| {
            sidebar.choose_mode(sidebar::Mode::Extension(panel), cx);
        });
    }

    fn reveal_followed_folder(
        &mut self,
        (seat, folder): (Seat, &str),
        cx: &mut Context<'_, Self>,
    ) {
        if let Seat::Pinned(tab) = seat {
            self.show_main_window_beside(tab, cx);
        }
        self.sidebar.update(cx, |sidebar, cx| {
            sidebar.reveal_folder(&sidebar::RowId::from(folder), cx);
        });
    }

    fn followed_tab(
        &self,
        (extension, tab): (&str, &str),
        params: Vec<(String, String)>,
    ) -> Option<(IdeTab, Params)> {
        let id = ExtensionId::new(extension).ok()?;
        let found = self.state.host().ide_tab(&id, tab)?;
        let mut params = params.into_iter();
        let extra = params.try_fold(Params::default(), |all, (key, value)| all.with(key, value));
        Some((found, extra.ok()?))
    }

    fn open_followed_tab(
        &mut self,
        from: Option<PaneId>,
        found: Option<(IdeTab, Params)>,
        cx: &mut Context<'_, Self>,
    ) {
        let (Some(from), Some((tab, extra))) = (from, found) else {
            tracing::info!("the follow-up tab cannot be opened");
            return;
        };
        self.state.follow_extension_tab(&from, (&tab, extra));
        self.refresh(cx);
    }

    pub(crate) fn close_withdrawn_extension_tabs(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let withdrawn = self.state.withdrawn_extension_tabs();
        if withdrawn.is_empty() {
            return;
        }
        self.guard(Closing::Withdrawn(withdrawn).into(), cx);
    }

    pub(crate) fn open_tab_from(
        &mut self,
        from: &PaneId,
        (tab, extra): (&IdeTab, Params),
        cx: &mut Context<'_, Self>,
    ) {
        self.state.open_extension_tab(from, (tab, extra));
        self.refresh(cx);
    }
}

#[cfg(test)]
mod tests {
    use crate::shell::shell_state::seat::Seat;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::pips::test_support::{Popped, popped};
    use crate::shell::shell_view::pips::test_support::{act_in, float, tabs};
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, listed, open_shell, panes_of, review_command, run_extension,
    };
    use crate::system::test_support::GIT_REVIEW;
    use gpui::TestAppContext;

    const PANELS: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","sidebars":["#,
        r#"{"id":"changes","title":"Changes","icon":"git-branch","entry":"ui/changes.html"}]}]}"#,
    );
    const RECORDS: &str = r#"{"extensions":[{"id":"git","desired":"enabled","state":"running"}],"safeMode":{"active":false,"blamed":[]}}"#;

    fn run_open_review(opened: &mut Opened) {
        run_extension(opened, &review_command());
    }

    #[gpui::test]
    fn the_open_review_command_opens_the_review_tab_beside_its_chat_once(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        run_open_review(&mut opened);
        run_open_review(&mut opened);
        shell.read_with(&opened.window, |shell, _| {
            let reviews = panes_of(shell, GIT_REVIEW);
            assert_eq!(reviews.len(), 1, "one review tab");
            let tab = shell.state.showing().unwrap();
            let group = tab.group_of(&reviews[0]).unwrap();
            assert_eq!(group.chat(), Some(&opened.pane), "in the chat's IDE shell");
            assert_eq!(tab.focused(), Some(&reviews[0]), "focused");
        });
    }

    fn opening(tab: &str) -> store::Outcome {
        store::Outcome::OpenIdeTab {
            extension: "git".into(),
            tab: tab.into(),
            params: vec![("file".into(), "a.rs".into())],
        }
    }

    fn followed(
        opened: &mut Opened,
        tab: &str,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(opening(tab), window, cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_follow_up_opens_the_declared_tab_with_its_params_and_ignores_an_undeclared_one(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell(cx);
        followed(&mut opened, "nothing");
        let shell = opened.shell.clone();
        shell.read_with(&opened.window, |shell, _| {
            assert!(panes_of(shell, GIT_REVIEW).is_empty(), "undeclared tab");
        });
        followed(&mut opened, "review");
        shell.read_with(&opened.window, |shell, _| {
            let reviews = panes_of(shell, GIT_REVIEW);
            assert_eq!(reviews.len(), 1, "the declared tab");
            let params = &shell.state.layout().pane(&reviews[0]).unwrap().params;
            assert_eq!(params.get("file"), Some("a.rs"), "its params");
        });
    }

    fn sidebar_mode(opened: &Opened) -> sidebar::Mode {
        let read = |shell: &ShellView, cx: &gpui::App| shell.sidebar.read(cx).preferences().mode;
        opened.shell.read_with(&opened.window, read)
    }

    fn show_panel(
        opened: &mut Opened,
        panel: &sidebar::ExtensionPanel,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let outcome = store::Outcome::ShowPanel(panel.clone());
            shell.on_data_outcome(outcome, window, cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_follow_up_naming_a_listed_panel_switches_the_sidebar_to_it(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_chat((SPACE, "t1"), "t1");
            shell.data.sync_projects();
            crate::system::test_support::open_chat(&mut shell.state, "t1");
            shell.refresh(cx);
            shell
                .data
                .list_extension_folder((SPACE, "f"), (PANELS, RECORDS));
        });
        opened.window.run_until_parked();
        let panel = sidebar::ExtensionPanel::new("git", "changes");
        show_panel(&mut opened, &panel);
        assert_eq!(sidebar_mode(&opened), sidebar::Mode::Extension(panel));
    }

    #[gpui::test]
    fn a_follow_up_naming_a_panel_the_sidebar_does_not_list_leaves_its_mode(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell(cx);
        let before = sidebar_mode(&opened);
        show_panel(&mut opened, &sidebar::ExtensionPanel::new("git", "changes"));
        assert_eq!(sidebar_mode(&opened), before);
    }

    fn outcome_in(
        opened: &mut Opened,
        outcome: store::Outcome,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(outcome, window, cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_follow_up_entering_a_folder_opens_its_view(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let target = store::extensions::ViewTarget {
            extension: "dw".into(),
            name: "Deterministic Workflows".into(),
            view: "board".into(),
            on: true,
        };
        opened.space.show_view(("f1", target));
        outcome_in(&mut opened, store::Outcome::EnterFolder("f1".into()));
        let shell = opened.shell.clone();
        let boards = shell.read_with(&opened.window, |shell, _| {
            panes_of(shell, crate::system::test_support::DW_BOARD).len()
        });
        assert_eq!(boards, 1);
    }

    #[gpui::test]
    fn a_follow_up_revealing_a_folder_shows_the_chats_panel(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let panel = sidebar::ExtensionPanel::new("git", "changes");
        show_panel(&mut opened, &panel);
        outcome_in(&mut opened, store::Outcome::RevealFolder("f1".into()));
        assert_eq!(sidebar_mode(&opened), sidebar::Mode::Chats);
    }

    #[gpui::test]
    fn revealing_a_folder_from_a_floating_window_shows_it_in_the_main_one(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_chat((SPACE, "t1"), "t1");
            shell.data.sync_projects();
            crate::system::test_support::open_chat(&mut shell.state, "t1");
            crate::system::test_support::open_chat(&mut shell.state, "t2");
            shell.refresh(cx);
            shell
                .data
                .list_extension_folder((SPACE, "f"), (PANELS, RECORDS));
        });
        opened.window.run_until_parked();
        let panel = sidebar::ExtensionPanel::new("git", "changes");
        show_panel(&mut opened, &panel);
        assert_eq!(sidebar_mode(&opened), sidebar::Mode::Extension(panel));
        let floated = tabs(&opened)[0];
        let mut pip = float(&mut opened, floated);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        act_in(&shell, &mut pip, |shell, window, cx| {
            shell.state.take_seat(Seat::Pinned(floated));
            shell.run_follow_up(store::Outcome::RevealFolder("f".into()), window, cx);
        });
        pip.run_until_parked();
        opened.window.run_until_parked();
        assert_eq!(
            sidebar_mode(&opened),
            sidebar::Mode::Chats,
            "in the main window"
        );
        let brought_up = opened.window.update(|window, _| window.is_window_active());
        assert!(brought_up, "brought up");
    }

    const ACTION: &str = "/v1/ext/git/action";
    const SYNCING: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","commands":[{"id":"git.sync","when":["thread"],"keybinding":"mod+9"}],"#,
        r#""sidebars":[{"id":"changes","title":"Changes","icon":"git-branch","entry":"ui/changes.html"}]}]}"#,
    );
    const REVIEW: &str = r#"{"value":"{}","then":{"kind":"open-ide-tab","tab":"review"}}"#;
    const CHANGES: &str = r#"{"value":"{}","then":{"kind":"show-panel","panel":"changes"}}"#;

    #[derive(Clone, Copy, Debug)]
    enum Meanwhile {
        MovedToTheMainWindow,
        ClosedTheWindow,
    }

    const LATE: [Meanwhile; 2] = [Meanwhile::MovedToTheMainWindow, Meanwhile::ClosedTheWindow];

    fn answered_late(
        cx: &mut TestAppContext,
        (answer, meanwhile): (&str, Meanwhile),
    ) -> Popped {
        let mut popped = popped(cx, SYNCING);
        popped.daemon.ok("POST", ACTION, answer);
        popped.use_window();
        popped.pip.simulate_keystrokes("secondary-9");
        popped.use_main_window();
        if matches!(meanwhile, Meanwhile::ClosedTheWindow) {
            popped.close_window();
        }
        popped.drive();
        popped
    }

    #[gpui::test]
    fn a_late_tab_opens_beside_the_thread_of_the_window_that_asked(cx: &mut TestAppContext) {
        for meanwhile in LATE {
            let popped = answered_late(cx, (REVIEW, meanwhile));
            assert_eq!(
                popped.tabs_holding(GIT_REVIEW),
                [popped.floated],
                "{meanwhile:?}"
            );
        }
    }

    #[gpui::test]
    fn a_late_panel_shows_in_the_window_that_asked_or_the_one_its_tab_returned_to(
        cx: &mut TestAppContext
    ) {
        let changes = sidebar::Mode::Extension(sidebar::ExtensionPanel::new("git", "changes"));
        for meanwhile in LATE {
            let popped = answered_late(cx, (CHANGES, meanwhile));
            let seat = match meanwhile {
                Meanwhile::MovedToTheMainWindow => Seat::Pinned(popped.floated),
                Meanwhile::ClosedTheWindow => Seat::Main,
            };
            assert_eq!(popped.mode_of(seat), changes, "{meanwhile:?}");
            let others = match meanwhile {
                Meanwhile::MovedToTheMainWindow => popped.mode_of(Seat::Main),
                Meanwhile::ClosedTheWindow => sidebar::Mode::Chats,
            };
            assert_ne!(others, changes, "{meanwhile:?}");
        }
    }
}

use gpui::Context;
use panehost::IdeTab;
use protocol::{ExtensionId, PaneId, Params};

use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;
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
        cx: &mut Context<'_, Self>,
    ) {
        match outcome {
            store::Outcome::OpenIdeTab {
                extension,
                tab,
                params,
            } => self.open_followed_tab((&extension, &tab), params, cx),
            store::Outcome::ShowPanel(panel) => self.show_followed_panel(panel, cx),
            store::Outcome::EnterFolder(folder) => self.enter_folder(&folder, cx),
            store::Outcome::RevealFolder(folder) => self.reveal_followed_folder(&folder, cx),
            _ => {},
        }
    }

    fn show_followed_panel(
        &mut self,
        panel: sidebar::ExtensionPanel,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar_of(self.state.seat())
            .update(cx, |sidebar, cx| {
                sidebar.choose_mode(sidebar::Mode::Extension(panel), cx);
            });
    }

    fn reveal_followed_folder(
        &mut self,
        folder: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar_of(self.state.seat())
            .update(cx, |sidebar, cx| {
                sidebar.reveal_folder(&sidebar::RowId::from(folder), cx);
            });
    }

    fn open_followed_tab(
        &mut self,
        (extension, tab): (&str, &str),
        params: Vec<(String, String)>,
        cx: &mut Context<'_, Self>,
    ) {
        let found = ExtensionId::new(extension)
            .ok()
            .and_then(|id| self.state.host().ide_tab(&id, tab));
        let extra = params
            .into_iter()
            .try_fold(Params::default(), |all, (key, value)| all.with(key, value));
        let from = self.state.showing().and_then(|tab| tab.focused().cloned());
        let (Some(from), Some(found), Ok(extra)) = (from, found, extra) else {
            tracing::info!(extension, tab, "the follow-up tab cannot be opened");
            return;
        };
        self.state.follow_extension_tab(&from, (&found, extra));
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
    use crate::shell::shell_view::ShellView;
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
}

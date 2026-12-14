use gpui::Context;
use panehost::IdeTab;
use protocol::{ExtensionId, PaneId, Params};

use super::ShellView;
use crate::panes::kinds::core_panes::OPEN_REVIEW;

impl ShellView {
    pub(crate) fn open_review(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.open_extension_command(OPEN_REVIEW, Params::default(), cx);
    }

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

    pub(crate) fn open_followed(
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
            store::Outcome::ShowPanel(panel) => self.sidebar.update(cx, |sidebar, cx| {
                sidebar.choose_mode(sidebar::Mode::Extension(panel), cx);
            }),
            other => tracing::warn!(?other, "not a follow-up that opens a tab or a panel"),
        }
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
        self.open_tab_from(&from, (&found, extra), cx);
    }

    pub(crate) fn close_withdrawn_extension_tabs(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let withdrawn = self.state.withdrawn_extension_tabs();
        if withdrawn.is_empty() {
            return;
        }
        self.apply_guarded(withdrawn, cx);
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
    use gpui::TestAppContext;
    use keymap::ShellCommand;

    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::test_support::{Opened, open_shell, panes_of};
    use crate::test_support::GIT_REVIEW;

    fn run_open_review(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_shell_command(ShellCommand::OpenReview, window, cx);
        });
        opened.window.run_until_parked();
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

    #[gpui::test]
    fn a_follow_up_naming_a_panel_the_sidebar_does_not_list_leaves_its_mode(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell(cx);
        let mode = |opened: &Opened| {
            let read =
                |shell: &ShellView, cx: &gpui::App| shell.sidebar.read(cx).preferences().mode;
            opened.shell.read_with(&opened.window, read)
        };
        let before = mode(&opened);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let panel = sidebar::ExtensionPanel::new("git", "changes");
            shell.on_data_outcome(store::Outcome::ShowPanel(panel), window, cx);
        });
        assert_eq!(mode(&opened), before);
    }
}

use gpui::Context;
use panehost::IdeTab;
use protocol::{PaneId, Params};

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
}

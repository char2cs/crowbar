use gpui::{Context, Window};
use sidebar::ActiveSpace as _;
use store::footer::Mode;

use crate::shell::dialogs::modal::modal_runner::{FollowUp, Refusal, Then};
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(super) fn run_modal_then(
        &mut self,
        (extension, then): (&str, Option<Then>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(then) = then else {
            return;
        };
        let outcome = then.and_then(|follow_up| self.outcome_of(extension, follow_up));
        match outcome {
            Ok(outcome) => self.on_data_outcome(outcome, window, cx),
            Err(refusal) => {
                self.show_refusal(
                    "The follow-up was not run".to_owned(),
                    refusal.to_string(),
                    cx,
                );
            },
        }
    }

    fn outcome_of(
        &self,
        extension: &str,
        follow_up: FollowUp,
    ) -> Result<store::Outcome, Refusal> {
        match follow_up {
            FollowUp::IdeTab { tab, params } => Ok(store::Outcome::OpenIdeTab {
                extension: extension.to_owned(),
                tab,
                params,
            }),
            FollowUp::NewThread { parent, mode } => self.new_thread_outcome(parent, mode),
        }
    }

    fn new_thread_outcome(
        &self,
        parent: String,
        mode: Mode,
    ) -> Result<store::Outcome, Refusal> {
        let project = self.data.view().active_project();
        let home = project.and_then(|project| self.data.home_draft(&project));
        let draft = home.ok_or(Refusal::NoSpace)?;
        Ok(store::Outcome::OpenDraft(store::DraftThread {
            folder: parent,
            mode,
            ..draft
        }))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use protocol::ModalResult;
    use serde_json::json;

    use crate::shell::dialogs::modal::modal_runner::test_support::opening;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::drive::commands::global::modal_commands::tests::{
        click_item, open, open_pane, page, page_says, records, seeded, toasts,
    };
    use crate::shell::shell_view::test_support::{Opened, listed, panes_of};
    use crate::system::test_support::GIT_REVIEW;

    fn close_with(
        opened: &mut Opened,
        then: serde_json::Value,
    ) {
        seeded(opened, &records("enabled", "running"));
        click_item(opened, "git.discard");
        let result = ModalResult {
            then: Some(then),
            ..ModalResult::default()
        };
        page_says(opened, (&page(), Some(result)));
    }

    fn new_thread_open(opened: &Opened) -> bool {
        opened
            .shell
            .read_with(&opened.window, |shell, _| shell.new_thread.is_some())
    }

    fn reviews(opened: &Opened) -> usize {
        let count = |shell: &ShellView, _: &gpui::App| panes_of(shell, GIT_REVIEW).len();
        opened.shell.read_with(&opened.window, count)
    }

    #[gpui::test]
    fn a_result_that_follows_with_an_ide_tab_opens_it_after_the_post(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        close_with(
            &mut opened,
            json!({"kind": "open-ide-tab", "tab": "review"}),
        );
        assert_eq!(reviews(&opened), 1);
        assert_eq!(open_pane(&opened), None, "never a modal");
        assert!(!new_thread_open(&opened));
    }

    #[gpui::test]
    fn a_result_that_follows_with_a_new_thread_opens_the_new_thread_modal(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let then = json!({"kind": "open-new-thread", "parent": "f", "mode": "import"});
        close_with(&mut opened, then);
        assert!(new_thread_open(&opened));
        assert_eq!(open_pane(&opened), None, "never an extension modal");
        assert_eq!(reviews(&opened), 0);
    }

    #[gpui::test]
    fn every_other_follow_up_is_refused_with_a_toast_and_opens_nothing(cx: &mut TestAppContext) {
        let cases = [
            json!({"kind": "open-thread", "thread": "t"}),
            json!({"kind": "show-panel", "panel": "changes"}),
            json!({"kind": "open-new-thread", "parent": "f", "mode": "clone"}),
        ];
        for then in cases {
            let mut opened = listed(cx);
            seeded(&mut opened, &records("enabled", "running"));
            let before = toasts(&opened);
            close_with(&mut opened, then.clone());
            assert_eq!(toasts(&opened) - before, 1, "{then}");
            assert_eq!(open_pane(&opened), None, "{then}");
            assert!(!new_thread_open(&opened), "{then}");
        }
    }

    #[gpui::test]
    fn a_follow_up_runs_only_when_an_on_close_post_was_made(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        open(&mut opened, &opening(None, None));
        let before = toasts(&opened);
        let result = ModalResult {
            then: Some(json!({"kind": "open-new-thread", "parent": "f", "mode": "import"})),
            ..ModalResult::default()
        };
        page_says(&mut opened, (&page(), Some(result)));
        assert_eq!(open_pane(&opened), None);
        assert_eq!(
            (toasts(&opened) - before, new_thread_open(&opened)),
            (0, false)
        );
    }
}

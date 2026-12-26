use gpui::App;
use protocol::{PaneId, ShellFrame};
use store::footer::{Contributor, relay};

use crate::panes::surface::kinds::core::core_panes::draft_of;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn follow_footer(
        &self,
        cx: &App,
    ) {
        let wanted = self.new_thread_pane(cx).and_then(|pane| {
            let space = self.state.space();
            let mut held = self.state.layout().composers();
            let held = held.find(|(at, held)| at.as_str() == space && held.pane_id == *pane);
            let draft = draft_of(space.as_str(), &held?.1.params)?;
            Some((pane.as_str().to_owned(), draft))
        });
        self.data
            .follow_footer(wanted.as_ref().map(|(pane, draft)| (pane.as_str(), draft)));
    }

    pub(crate) fn relay_footer(
        &self,
        (pane, space): (&str, &str),
        contributors: &[Contributor],
    ) {
        let Ok(pane) = PaneId::new(pane) else {
            return;
        };
        let name_of = |extension: &str| self.data.extension_name(space, extension);
        let (items, state) = relay(contributors, name_of);
        let frames = [
            ShellFrame::NewThreadFooter { items },
            ShellFrame::NewThreadFooterState(state),
        ];
        for frame in &frames {
            self.tell_page(&pane, frame);
        }
    }

    fn tell_page(
        &self,
        pane: &PaneId,
        frame: &ShellFrame,
    ) {
        if let Err(error) = self.state.host().send(pane, frame) {
            tracing::debug!(%error, "the new-thread footer could not be told yet");
        }
    }

    pub(super) fn serve_footer(
        &self,
        mounted: &[PaneId],
        retries: &[PaneId],
    ) {
        for pane in mounted {
            self.data.resend_footer(pane.as_str());
        }
        for pane in retries {
            self.data.retry_footer(pane.as_str());
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use protocol::PaneFrame;
    use store::footer::{Contributor, ContributorState};
    use webview::Call;

    use super::*;
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, in_modal, listed, register, run, tell_shell,
    };

    fn with_modal(cx: &mut TestAppContext) -> (Opened, PaneId) {
        let mut opened = listed(cx);
        let chat = opened.pane.clone();
        register(&mut opened, &chat);
        run(&mut opened, ShellCommand::NewTab);
        let composing = in_modal(&opened).expect("the modal");
        register(&mut opened, &composing);
        (opened, composing)
    }

    fn told_to_the_page(opened: &Opened) -> Vec<String> {
        let calls = opened.mock.calls();
        let evals = calls.into_iter().filter_map(|call| match call {
            Call::Eval { script, .. } => Some(script.replace("\\\"", "\"")),
            _ => None,
        });
        evals.collect()
    }

    #[gpui::test]
    fn the_footer_and_who_is_awaited_reach_the_modal_page(cx: &mut TestAppContext) {
        let (opened, composing) = with_modal(cx);
        let waiting = Contributor {
            extension: "git".into(),
            state: ContributorState::Waiting,
        };
        opened.shell.read_with(&opened.window, |shell, _| {
            shell.relay_footer((composing.as_str(), SPACE), &[waiting]);
        });
        let told = told_to_the_page(&opened);
        let expected = [
            r#""kind":"slot.new-thread.footer","items":[]"#,
            r#""kind":"slot.new-thread.footer.state","waiting":["git"],"didNotAnswer":[]"#,
        ];
        for part in expected {
            assert!(told.iter().any(|script| script.contains(part)), "{part}");
        }
    }

    #[gpui::test]
    fn a_retry_from_the_page_leaves_the_modal_open(cx: &mut TestAppContext) {
        let (mut opened, composing) = with_modal(cx);
        tell_shell(&mut opened, (&composing, PaneFrame::NewThreadFooterRetry));
        assert_eq!(in_modal(&opened), Some(composing));
    }
}

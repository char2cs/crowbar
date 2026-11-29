use protocol::{PaneId, ShellFrame};

use crate::panes::editor::document_request::DocumentRequest;
use crate::panes::editor::document_source::save_failed;
use crate::shell::inbox::request_queue::send;
use crate::shell::inbox::shell_request::ShellRequest;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn request_saves(
        &self,
        panes: &[PaneId],
    ) {
        for pane in panes {
            self.request_save(pane);
        }
    }

    pub(super) fn request_closing_saves(
        &self,
        panes: &[PaneId],
    ) {
        let editors = self.source.native().editors();
        let untitled = |pane: &PaneId| editors.untitled_chat(pane).is_some();
        let (unnamed, mut asked): (Vec<PaneId>, Vec<PaneId>) =
            panes.iter().cloned().partition(untitled);
        asked.extend(unnamed.into_iter().next());
        self.request_saves(&asked);
    }

    pub(crate) fn request_next_save_as(&self) {
        let editors = self.source.native().editors();
        let flags = self.state.dirty();
        let saving = self.closes.current().filter(|pending| pending.is_saving());
        let unnamed =
            |pane: &&PaneId| flags.contains(pane) && editors.untitled_chat(pane).is_some();
        if let Some(pane) = saving.and_then(|pending| pending.dirty().iter().find(unnamed)) {
            self.request_save(pane);
        }
    }

    pub(crate) fn abandon_save(
        &self,
        pane: &PaneId,
    ) {
        send(&self.requests, ShellRequest::SaveAbandoned(pane.clone()));
    }

    fn request_save(
        &self,
        pane: &PaneId,
    ) {
        if self.source.native().editors().contains(pane) {
            return send(
                &self.requests,
                ShellRequest::Document(DocumentRequest::Save { pane: pane.clone() }),
            );
        }
        if let Err(error) = self.state.host().send(pane, &ShellFrame::Save) {
            send(&self.requests, save_failed(pane.clone(), &error));
        }
    }
}

#[cfg(test)]
mod tests {
    use super::super::test_support::{
        alerts_asked, close_window, document, saved_as, untitled_typed,
    };
    use super::*;
    use crate::shell::shell_view::tests::{Opened, open_shell, open_started_shell};

    fn saves_asked(mock: &webview::MockPlatform) -> usize {
        let asks = |call: &&webview::Call| matches!(call, webview::Call::Eval { script, .. } if script.contains("pane.save"));
        mock.calls().iter().filter(asks).count()
    }

    #[gpui::test]
    fn ctrl_shift_s_asks_every_unsaved_pane_to_save(cx: &mut gpui::TestAppContext) {
        let mut opened = open_shell(cx);
        let pane = opened.pane.clone();
        opened
            .shell
            .update(&mut opened.window, |shell, _| shell.state.mark_dirty(pane));
        let before = saves_asked(&opened.mock);
        opened
            .window
            .simulate_keystrokes(&crate::shell::shell_view::test_support::keys_of(
                keymap::ShellCommand::SaveAll,
            ));
        opened.window.run_until_parked();
        assert_eq!(saves_asked(&opened.mock) - before, 1, "the dirty chat page");
    }

    #[derive(Debug, Clone, Copy)]
    enum Refusal {
        PromptDismissed,
        NoName,
        NameRefused,
        AnotherPromptOpen,
        TypedDuringTheWrite,
        SavedAsThenTyped,
    }

    const REFUSALS: [Refusal; 6] = [
        Refusal::PromptDismissed,
        Refusal::NoName,
        Refusal::NameRefused,
        Refusal::AnotherPromptOpen,
        Refusal::TypedDuringTheWrite,
        Refusal::SavedAsThenTyped,
    ];

    fn refuse(
        opened: &mut Opened,
        (refusal, pane): (Refusal, &PaneId),
    ) {
        match refusal {
            Refusal::PromptDismissed => opened.window.simulate_keystrokes("escape"),
            Refusal::NoName => opened.window.simulate_keystrokes("backspace enter"),
            Refusal::NameRefused => {
                opened.window.simulate_input("/etc/x");
                opened.window.simulate_keystrokes("enter");
            },
            Refusal::TypedDuringTheWrite => {
                let (pane, text) = (pane.clone(), "typ".to_owned());
                document(opened, DocumentRequest::Saved { pane, text });
            },
            Refusal::SavedAsThenTyped => saved_as(opened, pane, "typ"),
            Refusal::AnotherPromptOpen => {},
        }
        opened.window.run_until_parked();
    }

    fn rename_another_pane(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let other = PaneId::new("elsewhere").unwrap();
            shell.ask_rename((&other, "x"), window, cx);
        });
    }

    fn asked_again_after(
        refusal: Refusal,
        cx: &mut gpui::TestAppContext,
    ) -> usize {
        let mut opened = open_started_shell(cx);
        let pane = untitled_typed(&mut opened);
        let renaming = matches!(refusal, Refusal::AnotherPromptOpen);
        renaming.then(|| rename_another_pane(&mut opened));
        opened.mock.press_button(2);
        assert!(!close_window(&mut opened), "{refusal:?}: unsaved");
        refuse(&mut opened, (refusal, &pane));
        opened.mock.press_button(0);
        let before = alerts_asked(&opened);
        assert!(!close_window(&mut opened), "{refusal:?}: still unsaved");
        alerts_asked(&opened) - before
    }

    #[gpui::test]
    fn a_save_that_never_completes_cancels_the_waiting_close(cx: &mut gpui::TestAppContext) {
        for refusal in REFUSALS {
            assert_eq!(asked_again_after(refusal, cx), 1, "{refusal:?}");
        }
    }

    fn being_named(opened: &Opened) -> Option<PaneId> {
        opened.shell.read_with(&opened.window, |shell, _| {
            shell.name_prompt.as_ref().map(|(pane, _)| pane.clone())
        })
    }

    #[gpui::test]
    fn two_unnamed_files_saved_by_a_closing_window_are_named_one_after_the_other(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let first = untitled_typed(&mut opened);
        let second = untitled_typed(&mut opened);
        opened.mock.press_button(2);
        assert!(!close_window(&mut opened), "unsaved");
        let named = being_named(&opened).expect("one is being named");
        opened
            .shell
            .update(&mut opened.window, |shell, _| shell.name_prompt = None);
        saved_as(&mut opened, &named, "typed");
        let other = [first, second].into_iter().find(|pane| *pane != named);
        assert_eq!(being_named(&opened), other, "then the other one");
    }
}

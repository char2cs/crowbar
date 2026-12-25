use gpui::{Context, TaskExt as _, Window};
use protocol::{PaneId, ShellFrame};

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::editor::document::document_source::save_failed;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;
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
        let named = panes
            .iter()
            .filter(|pane| editors.untitled_chat(pane).is_none());
        named.for_each(|pane| self.request_save(pane));
        self.request_next_save_as();
    }

    pub(crate) fn request_next_save_as(&self) {
        send(&self.requests, ShellRequest::NameNextUntitled);
    }

    pub(crate) fn name_next_untitled(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let editors = self.source.native().editors();
        let flags = self.state.dirty();
        let saving = self.closes.current().filter(|pending| pending.is_saving());
        let unnamed =
            |pane: &&PaneId| flags.contains(pane) && editors.untitled_chat(pane).is_some();
        let next = saving.and_then(|pending| pending.dirty().iter().find(unnamed));
        if let Some(pane) = next.cloned() {
            self.save_document(&pane, window, cx);
        }
    }

    pub(crate) fn ask_to_recreate(
        &self,
        pane: &PaneId,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(name) = self.source.native().editors().file_name(pane) else {
            return;
        };
        let create = ui::AlertButton::new("Create It Again", ui::AlertRole::Accept);
        let said = "Saving creates it again with the text shown here.";
        let title = format!("{name} is gone from disk");
        let request = ui::AlertRequest::confirm(title, said, "Cancel", create);
        let answer = ui::NativeAlert::ask(request, window, cx);
        let pane = pane.clone();
        cx.spawn(async move |this, cx| {
            let chosen = answer.await;
            this.update(cx, |this, cx| this.recreate_answered(&pane, chosen, cx))
        })
        .detach_and_log_err(cx);
    }

    fn recreate_answered(
        &self,
        pane: &PaneId,
        chosen: Option<usize>,
        cx: &mut Context<'_, Self>,
    ) {
        if chosen != Some(ui::AlertRequest::GO) {
            return self.abandon_save(pane);
        }
        self.source.native().editors().recreate(pane, cx);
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
    use super::*;
    use crate::daemon::backend::BackendStatus;
    use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;
    use crate::shell::shell_view::drive::commands::global::closing::test_support::{
        HOST_FILE, alerts_asked, close_window, closing, document, open_over_files, quit_saving,
        restored_unseen, saved_as, typed_host_file, untitled_typed,
    };
    use crate::shell::shell_view::test_support::{Opened, open_shell, open_started_shell};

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
                opened.window.simulate_input("../x");
                opened.window.simulate_keystrokes("enter");
            },
            Refusal::TypedDuringTheWrite => {
                let (pane, text) = (pane.clone(), "typ".into());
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

    type Step = fn(&mut Opened);

    fn halt_gate(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            let halted = startup::Input::Halted(startup::HaltReport::new("disk full"));
            shell.startup.update(cx, |gate, cx| gate.apply(halted, cx));
        });
        opened.window.run_until_parked();
    }

    fn looping() -> BackendStatus {
        BackendStatus::CrashLoop("exited 4 times".into())
    }

    fn loop_the_backend(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.follow_crash(&looping(), cx);
        });
        opened.window.run_until_parked();
    }

    const COVERED_SAVES: [(&str, [Step; 2]); 3] = [
        ("halted, then quit", [halt_gate, quit_saving]),
        ("quit, then halted", [quit_saving, halt_gate]),
        ("quit, then crash looping", [quit_saving, loop_the_backend]),
    ];

    fn typed_untitled_then(
        steps: [Step; 2],
        cx: &mut gpui::TestAppContext,
    ) -> Opened {
        let mut opened = open_started_shell(cx);
        untitled_typed(&mut opened);
        for step in steps {
            step(&mut opened);
        }
        opened
    }

    #[gpui::test]
    fn a_covered_window_never_waits_on_a_save_as_prompt(cx: &mut gpui::TestAppContext) {
        for (name, steps) in COVERED_SAVES {
            let mut opened = typed_untitled_then(steps, cx);
            assert_eq!(being_named(&opened), None, "{name}: no hidden prompt");
            assert!(!closing(&opened), "{name}: nothing waits");
            let before = alerts_asked(&opened);
            quit_saving(&mut opened);
            assert_eq!(alerts_asked(&opened) - before, 1, "{name}: asks again");
        }
    }

    #[gpui::test]
    fn no_name_is_asked_for_under_the_crash_sheet(cx: &mut gpui::TestAppContext) {
        let mut opened = open_started_shell(cx);
        let pane = untitled_typed(&mut opened);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.follow_crash(&looping(), cx);
            shell.save_document(&pane, window, cx);
            assert!(shell.name_prompt.is_none());
        });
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

    #[gpui::test]
    fn a_close_cancelled_by_a_save_as_names_no_further_file(cx: &mut gpui::TestAppContext) {
        let mut opened = open_started_shell(cx);
        untitled_typed(&mut opened);
        untitled_typed(&mut opened);
        opened.mock.press_button(2);
        assert!(!close_window(&mut opened), "unsaved");
        let named = being_named(&opened).expect("one is being named");
        opened
            .shell
            .update(&mut opened.window, |shell, _| shell.name_prompt = None);
        saved_as(&mut opened, &named, "typ");
        assert!(!closing(&opened), "typed since, so cancelled");
        assert_eq!(being_named(&opened), None, "and nothing more is asked");
    }

    #[gpui::test]
    fn saving_a_restored_file_that_was_never_drawn_writes_its_draft_and_quits(
        cx: &mut gpui::TestAppContext
    ) {
        let (mut opened, documents) = open_over_files(cx);
        restored_unseen(&mut opened);
        quit_saving(&mut opened);
        let written = (HOST_FILE.to_owned(), "typed".to_owned());
        assert_eq!(documents.writes(), [written]);
        assert_eq!(opened.quits.get(), 1, "and the close ran");
    }

    #[gpui::test]
    fn an_earlier_write_ending_leaves_the_close_waiting_for_its_own(cx: &mut gpui::TestAppContext) {
        for earlier in [Ok(()), Err(500)] {
            let (mut opened, documents) = open_over_files(cx);
            documents.hold_writes();
            let pane = typed_host_file(&mut opened);
            document(&mut opened, DocumentRequest::Save { pane });
            opened.window.simulate_input("y");
            quit_saving(&mut opened);
            documents.finish_write(earlier);
            opened.window.run_until_parked();
            assert!(closing(&opened), "{earlier:?}: still saving");
            documents.finish_write(Ok(()));
            opened.window.run_until_parked();
            assert_eq!(opened.quits.get(), 1, "{earlier:?}: then it quit");
        }
    }

    #[gpui::test]
    fn a_write_landing_for_a_pane_that_left_still_resumes_the_close(cx: &mut gpui::TestAppContext) {
        let (mut opened, documents) = open_over_files(cx);
        documents.hold_writes();
        let pane = typed_host_file(&mut opened);
        quit_saving(&mut opened);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.apply(vec![layout::Command::ClosePane { pane }]);
            shell.refresh(cx);
        });
        documents.finish_write(Ok(()));
        opened.window.run_until_parked();
        assert_eq!(opened.quits.get(), 1, "nothing is left to wait for");
    }

    fn quit_saving_a_dirty_page(cx: &mut gpui::TestAppContext) -> (Opened, PaneId) {
        let mut opened = open_started_shell(cx);
        let page = opened.pane.clone();
        let dirtied = page.clone();
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.state.mark_dirty(dirtied);
        });
        let before = saves_asked(&opened.mock);
        quit_saving(&mut opened);
        assert_eq!(saves_asked(&opened.mock) - before, 1, "asked to save");
        (opened, page)
    }

    fn page_reports_clean(
        opened: &mut Opened,
        pane: PaneId,
    ) {
        let text = r#"{"sdk":1,"kind":"pane.setDirty","dirty":false}"#.to_owned();
        let message = panehost::IpcMessage { pane, text };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_ipc(message, window, cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_close_saving_a_web_page_runs_once_the_page_reports_itself_clean(
        cx: &mut gpui::TestAppContext
    ) {
        let (mut opened, page) = quit_saving_a_dirty_page(cx);
        assert_eq!(opened.quits.get(), 0, "not before the save");
        page_reports_clean(&mut opened, page);
        assert_eq!(opened.quits.get(), 1, "then it quit");
    }

    #[gpui::test]
    fn a_web_page_that_never_answers_a_save_does_not_hold_the_next_close(
        cx: &mut gpui::TestAppContext
    ) {
        let (mut opened, _page) = quit_saving_a_dirty_page(cx);
        let before = alerts_asked(&opened);
        quit_saving(&mut opened);
        assert_eq!(alerts_asked(&opened) - before, 1, "asked again");
        assert_eq!(opened.quits.get(), 0, "still unsaved");
    }

    #[gpui::test]
    fn a_quit_after_a_saving_page_was_removed_does_not_wait_for_it(cx: &mut gpui::TestAppContext) {
        let (mut opened, page) = quit_saving_a_dirty_page(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell
                .state
                .apply(vec![layout::Command::ClosePane { pane: page }]);
            shell.request_quit(cx);
        });
        opened.window.run_until_parked();
        assert_eq!(opened.quits.get(), 1, "nothing is left to save");
    }

    #[gpui::test]
    fn a_departing_chat_leaves_a_close_waiting_on_a_web_page(cx: &mut gpui::TestAppContext) {
        let (mut opened, page) = quit_saving_a_dirty_page(cx);
        let close = layout::Command::ClosePane { pane: page.clone() };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.guard(Closing::Departed(vec![close]).into(), cx);
        });
        page_reports_clean(&mut opened, page);
        assert_eq!(opened.quits.get(), 1, "the quit still ran");
    }

    #[gpui::test]
    fn a_withdrawn_tab_leaves_a_close_waiting_on_a_web_page(cx: &mut gpui::TestAppContext) {
        let (mut opened, page) = quit_saving_a_dirty_page(cx);
        let close = layout::Command::ClosePane { pane: page.clone() };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.guard(Closing::Withdrawn(vec![close]).into(), cx);
        });
        page_reports_clean(&mut opened, page);
        assert_eq!(opened.quits.get(), 1, "the quit still ran");
    }

    #[gpui::test]
    fn saving_a_restored_file_changed_on_disk_says_so_instead_of_overwriting_it(
        cx: &mut gpui::TestAppContext
    ) {
        let (mut opened, documents) = open_over_files(cx);
        documents.holding(HOST_FILE, "moved");
        restored_unseen(&mut opened);
        let said = |opened: &Opened| {
            let count = |shell: &ShellView, cx: &gpui::App| shell.notices.read(cx).len();
            opened.shell.read_with(&opened.window, count)
        };
        let before = said(&opened);
        quit_saving(&mut opened);
        assert!(documents.writes().is_empty(), "disk is kept");
        assert_eq!(said(&opened) - before, 1, "told it changed on disk");
        assert_eq!(opened.quits.get(), 0, "not quit");
        assert!(!closing(&opened), "the close is given up");
        quit_saving(&mut opened);
        let written = (HOST_FILE.to_owned(), "typed".to_owned());
        assert_eq!(documents.writes(), [written], "saved once told");
        assert_eq!(opened.quits.get(), 1);
    }

    fn answer_dialogs(
        opened: &mut Opened,
        button: usize,
    ) {
        let ask: ui::AskAlert = std::rc::Rc::new(move |_, _, _| gpui::Task::ready(Some(button)));
        opened
            .window
            .update(|_, cx| cx.set_global(ui::NativeAlert::new(ask)));
    }

    fn deleted_and_saved(
        cx: &mut gpui::TestAppContext,
        button: usize,
    ) -> usize {
        let (mut opened, documents) = open_over_files(cx);
        let pane = typed_host_file(&mut opened);
        opened.shell.update(&mut opened.window, |shell, cx| {
            let editors = shell.source.native().editors();
            let document = editors.document_of(&pane, cx).expect("the file is shown");
            let since = document.read(cx).save_mark();
            let failure = editor::OpenFailure::of(HOST_FILE, 404, None);
            assert!(editors.disk_missing((&pane, failure, since), cx));
        });
        documents.refusing(HOST_FILE, 404);
        answer_dialogs(&mut opened, button);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.request_saves(std::slice::from_ref(&pane));
        });
        opened.window.run_until_parked();
        documents.writes().len()
    }

    #[gpui::test]
    fn saving_a_deleted_file_creates_it_only_once_agreed(cx: &mut gpui::TestAppContext) {
        assert_eq!(deleted_and_saved(cx, 0), 0, "cancelled");
        assert_eq!(deleted_and_saved(cx, ui::AlertRequest::GO), 1, "agreed");
    }

    #[gpui::test]
    fn a_reread_that_failed_leaves_a_newer_write_on_its_way(cx: &mut gpui::TestAppContext) {
        let (mut opened, documents) = open_over_files(cx);
        documents.hold_writes();
        let pane = typed_host_file(&mut opened);
        document(&mut opened, DocumentRequest::Save { pane: pane.clone() });
        let (failed, reason) = (pane.clone(), "too large".to_owned());
        document(
            &mut opened,
            DocumentRequest::RereadFailed {
                pane: failed,
                reason,
            },
        );
        let writing = opened.shell.read_with(&opened.window, |shell, _| {
            shell.source.native().editors().is_writing(&pane)
        });
        assert!(writing, "the write was not ended by the reread");
    }

    fn saved_untitled_under(
        cx: &mut gpui::TestAppContext,
        name: &str,
    ) -> (
        Opened,
        std::rc::Rc<crate::system::test_support::FakeDocuments>,
    ) {
        asked_to_name(cx, name, |opened, pane| {
            document(opened, DocumentRequest::Save { pane });
        })
    }

    fn asked_to_name(
        cx: &mut gpui::TestAppContext,
        name: &str,
        ask: fn(&mut Opened, PaneId),
    ) -> (
        Opened,
        std::rc::Rc<crate::system::test_support::FakeDocuments>,
    ) {
        let (mut opened, documents) = open_over_files(cx);
        let pane = untitled_typed(&mut opened);
        let chat = opened.shell.read_with(&opened.window, |shell, _| {
            shell.source.native().editors().untitled_chat(&pane)
        });
        documents.loading(&chat.expect("untitled"));
        documents.holding("taken.rs", "theirs");
        ask(&mut opened, pane);
        opened.window.simulate_input(name);
        opened.window.simulate_keystrokes("enter");
        opened.window.run_until_parked();
        (opened, documents)
    }

    #[gpui::test]
    fn a_quit_goes_on_waiting_at_a_taken_name_until_it_is_named_or_cancelled(
        cx: &mut gpui::TestAppContext
    ) {
        let (mut opened, documents) = asked_to_name(cx, "taken.rs", |opened, _| {
            quit_saving(opened);
        });
        assert!(closing(&opened), "still waiting for a name");
        assert_eq!(documents.writes(), []);
        opened.window.simulate_keystrokes("escape");
        opened.window.run_until_parked();
        assert!(!closing(&opened), "cancelled");
        assert_eq!(opened.quits.get(), 0);
    }

    #[gpui::test]
    fn a_quit_stays_pending_when_the_name_cannot_be_looked_at(cx: &mut gpui::TestAppContext) {
        let (mut opened, documents) = open_over_files(cx);
        let pane = untitled_typed(&mut opened);
        documents.refusing("new.rs", 503);
        quit_saving(&mut opened);
        opened.window.simulate_input("new.rs");
        opened.window.simulate_keystrokes("enter");
        opened.window.run_until_parked();
        assert!(closing(&opened), "the box stays, so the quit does");
        assert!(being_named(&opened).is_some());
        assert_eq!(documents.writes(), []);
        documents.refusing("new.rs", 404);
        opened.window.simulate_keystrokes("enter");
        opened.window.run_until_parked();
        assert_eq!(documents.writes().len(), 1, "{pane}: the daemon is back");
        assert_eq!(opened.quits.get(), 1, "and the quit went on");
    }

    #[gpui::test]
    fn save_as_an_existing_name_writes_nothing_and_keeps_the_prompt(cx: &mut gpui::TestAppContext) {
        let (mut opened, documents) = saved_untitled_under(cx, "taken.rs");
        assert_eq!(documents.writes(), []);
        assert!(being_named(&opened).is_some(), "choose another");
        opened.window.simulate_input("2");
        opened.window.simulate_keystrokes("enter");
        opened.window.run_until_parked();
        let written: Vec<String> = documents.writes().into_iter().map(|w| w.0).collect();
        assert_eq!(written, ["taken.rs2"]);
        assert_eq!(being_named(&opened), None);
    }

    #[gpui::test]
    fn save_as_a_free_name_writes_it(cx: &mut gpui::TestAppContext) {
        let (opened, documents) = saved_untitled_under(cx, "new.rs");
        assert_eq!(documents.writes().len(), 1);
        assert_eq!(being_named(&opened), None);
    }

    type Attempt = fn(&mut Opened, &PaneId);

    fn told(opened: &Opened) -> usize {
        let count = |shell: &ShellView, cx: &gpui::App| shell.notices.read(cx).len();
        opened.shell.read_with(&opened.window, count)
    }

    fn shown_text(
        opened: &mut Opened,
        pane: &PaneId,
    ) -> Option<String> {
        opened.shell.update(&mut opened.window, |shell, cx| {
            let editors = shell.source.native().editors();
            let document = editors.document_of(pane, cx)?;
            Some(document.read(cx).text(cx))
        })
    }

    fn save_on_close(
        opened: &mut Opened,
        _: &PaneId,
    ) {
        opened.mock.press_button(2);
        close_window(opened);
    }

    fn save_before_quit(
        opened: &mut Opened,
        _: &PaneId,
    ) {
        quit_saving(opened);
    }

    fn save_by_keys(
        opened: &mut Opened,
        pane: &PaneId,
    ) {
        document(opened, DocumentRequest::Save { pane: pane.clone() });
        opened.mock.press_button(0);
        close_window(opened);
    }

    const UNSAVEABLE: [(&str, Attempt); 3] = [
        ("save on close", save_on_close),
        ("save before quit", save_before_quit),
        ("save by keys, then cancel", save_by_keys),
    ];

    #[gpui::test]
    fn a_save_with_nowhere_to_go_keeps_the_text_and_says_so_once(cx: &mut gpui::TestAppContext) {
        for (name, attempt) in UNSAVEABLE {
            let (mut opened, documents) = open_over_files(cx);
            let pane = typed_host_file(&mut opened);
            let typed = shown_text(&mut opened, &pane);
            documents.depart("t1");
            let before = told(&opened);
            attempt(&mut opened, &pane);
            assert_eq!(documents.writes(), [], "{name}");
            assert_eq!(told(&opened) - before, 1, "{name}: one toast");
            assert_eq!(shown_text(&mut opened, &pane), typed, "{name}: kept");
            assert!(!closing(&opened), "{name}: nothing waits");
            assert_eq!(opened.quits.get(), 0, "{name}");
        }
    }

    #[gpui::test]
    fn discarding_an_unsaveable_text_lets_a_waiting_quit_go_on(cx: &mut gpui::TestAppContext) {
        let (mut opened, documents) = open_over_files(cx);
        typed_host_file(&mut opened);
        documents.depart("t1");
        opened.mock.press_button(1);
        opened
            .shell
            .update(&mut opened.window, ShellView::request_quit);
        opened.window.run_until_parked();
        assert_eq!(opened.quits.get(), 1);
        assert_eq!(documents.writes(), []);
    }
}

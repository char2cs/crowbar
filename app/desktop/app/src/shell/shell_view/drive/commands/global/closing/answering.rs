use gpui::{Context, Window};
use layout::Command;
use protocol::PaneId;

use crate::panes::strip::tracking::dirty::close_guard::{dirty_among, losing_nothing};
use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;
use crate::shell::dialogs::prompt::unsaved::dialog::pending_close::PendingClose;
use crate::shell::dialogs::prompt::unsaved::queue::close_choice::CloseChoice;
use crate::shell::dialogs::prompt::unsaved::queue::close_step::CloseStep;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn choose_closing(
        &mut self,
        choice: CloseChoice,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pending) = self.closes.take() else {
            return cx.notify();
        };
        if choice == CloseChoice::Cancel {
            self.closes.call_off_quit();
        }
        if choice == CloseChoice::Save {
            self.request_closing_saves(pending.dirty());
        }
        let step = pending.choose(choice, &self.state.dirty());
        self.advance(step, window, cx);
    }

    pub(super) fn give_up_on_pages(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(page) = self.awaited_page() else {
            return;
        };
        let step = self.closes.take().map(|pending| pending.abandon(&page));
        if let Some(CloseStep::Run(Closing::Rescue(commands), _)) = step {
            self.close_keeping_text(commands, cx);
        }
    }

    fn awaited_page(&self) -> Option<PaneId> {
        let pending = self
            .closes
            .current()
            .filter(|pending| pending.is_saving())?;
        let editors = self.source.native().editors();
        let flags = self.state.dirty();
        let unsaved = pending.dirty().iter().filter(|pane| flags.contains(pane));
        let mut unsaved = unsaved.peekable();
        let first = (*unsaved.peek()?).clone();
        unsaved.all(|pane| !editors.contains(pane)).then_some(first)
    }

    pub(crate) fn resume_closing(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pending) = self.closes.take() else {
            return;
        };
        let step = pending.settle(&self.state.dirty());
        self.advance(step, window, cx);
    }

    pub(crate) fn on_save_abandoned(
        &mut self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(pending) = self.closes.take() else {
            return;
        };
        let step = pending.abandon(pane);
        self.advance(step, window, cx);
    }

    fn advance(
        &mut self,
        step: CloseStep<PendingClose>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match step {
            CloseStep::Run(closing, discarded) => {
                self.forget_discarded(&discarded);
                self.run_closing(closing, window, cx);
            },
            CloseStep::Wait(pending) => self.closes.hold(pending),
            CloseStep::Ask(pending) => self.ask_before_closing(pending, cx),
            CloseStep::Stop => self.ask_queued(window, cx),
        }
        cx.notify();
    }

    fn forget_discarded(
        &mut self,
        discarded: &[PaneId],
    ) {
        for pane in discarded {
            self.source.native().editors().discard_draft(pane);
            self.state.clear_dirty(pane);
        }
    }

    fn run_closing(
        &mut self,
        closing: Closing,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match closing {
            Closing::Panes(_) | Closing::Departed(_) | Closing::Withdrawn(_) => {
                self.apply_closing(&closing);
                self.refresh(cx);
            },
            Closing::Rescue(commands) => self.close_keeping_text(commands, cx),
            Closing::Window => {
                self.close_web_views(cx);
                return self.close_main_window(window, cx);
            },
            Closing::Quit => return (self.ports.quit)(cx),
        }
        self.ask_queued(window, cx);
    }

    fn close_main_window(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let main = self.window_of_seat(Seat::Main);
        if window.window_handle() == main {
            return window.remove_window();
        }
        let closed = main.update(cx, |_, main, _| main.remove_window());
        closed.unwrap_or_default();
    }

    fn ask_queued(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(closing) = self.ask_next(cx) {
            self.run_closing(closing, window, cx);
        }
    }

    fn close_keeping_text(
        &mut self,
        commands: Vec<Command>,
        cx: &mut Context<'_, Self>,
    ) {
        let layout = self.state.layout();
        let unsaved = dirty_among(layout, &commands, &self.state.dirty());
        let editors = self.source.native().editors();
        let rescued = editors.rescue(&unsaved, cx);
        let closing = losing_nothing(layout, commands, (&unsaved, &rescued));
        let closed = closing.iter().flat_map(|command| layout.closed_by(command));
        editors.let_go(&closed.collect::<Vec<_>>());
        self.state.apply(closing);
        self.refresh(cx);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::surface::editor::document::document_request::DocumentRequest;
    use crate::shell::inbox::request::shell_request::ShellRequest;
    use crate::shell::inbox::signal::request_queue::send;
    use crate::shell::shell_view::drive::commands::global::closing::test_support::{
        FILE, alerts_asked, answer, close_window, open_over_files, quit_saving, restored_unseen,
        typed_host_file, unsaved_file,
    };
    use crate::shell::shell_view::drive::commands::global::closing::test_support::{
        HOST_FILE, host_file, open,
    };
    use crate::shell::shell_view::drive::commands::global::closing::test_support::{
        document, focus,
    };
    use crate::shell::shell_view::pips::test_support::{float, tab_of, tabs, with_two_tabs};
    use crate::shell::shell_view::test_support::{Opened, open_started_shell};
    use crate::system::test_support::{FakeDocuments, memory_drafts};
    use webview::{Call, ParentWindow};

    const QUIET: std::time::Duration = std::time::Duration::from_secs(1);
    const DISCARD_BUTTON: usize = 1;
    const SAVE_BUTTON: usize = 2;

    fn typed_refused_file(opened: &mut Opened) -> PaneId {
        let pane = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.open_spec(Ok(host_file()), cx);
            let focused = shell.state.showing().and_then(layout::Tab::focused);
            focused.cloned().expect("the file pane has focus")
        });
        let read = DocumentRequest::Read {
            pane: pane.clone(),
            read: Ok("fn a() {}".into()),
        };
        document(opened, read);
        focus(opened, &pane);
        opened.window.simulate_input("x");
        opened.window.run_until_parked();
        pane
    }

    #[gpui::test]
    fn a_refused_save_of_a_departed_chat_s_file_keeps_its_text_and_closes_it(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let file = typed_refused_file(&mut opened);
        opened.mock.press_button(2);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.close_departed((&["t1".to_owned()], &[]), cx);
        });
        opened.window.run_until_parked();
        assert!(!open(&opened, &file), "rescued and closed");
        let kept = memory_drafts(&opened.drafts);
        let draft = kept.get(&editor::host_uri(HOST_FILE));
        assert!(draft.is_some_and(|draft| draft.detached), "{draft:?}");
    }

    fn dirtied_later(opened: &mut Opened) {
        let late = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.state.mark_dirty(late);
        });
    }

    fn quit_discarding_while_another_turns_unsaved((opened, _): (&mut Opened, &FakeDocuments)) {
        opened
            .shell
            .update(&mut opened.window, ShellView::request_quit);
        dirtied_later(opened);
        answer(opened, CloseChoice::Discard);
    }

    fn quit_saving_while_another_turns_unsaved((opened, documents): (&mut Opened, &FakeDocuments)) {
        quit_saving(opened);
        dirtied_later(opened);
        documents.finish_write(Ok(()));
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn work_that_turned_unsaved_after_the_question_is_asked_about_before_quitting(
        cx: &mut gpui::TestAppContext
    ) {
        let cases = [
            quit_discarding_while_another_turns_unsaved,
            quit_saving_while_another_turns_unsaved,
        ];
        for (case, quit) in cases.into_iter().enumerate() {
            let (mut opened, documents) = open_over_files(cx);
            documents.hold_writes();
            typed_host_file(&mut opened);
            let before = alerts_asked(&opened);
            quit((&mut opened, &documents));
            assert_eq!(opened.quits.get(), 0, "case {case}: not quit");
            assert_eq!(alerts_asked(&opened) - before, 2, "case {case}: asked");
        }
    }

    type HeldQuit = (Option<usize>, bool, usize);

    const HELD_QUITS: [HeldQuit; 4] = [
        (None, false, 0),
        (None, true, 0),
        (Some(DISCARD_BUTTON), false, 1),
        (Some(DISCARD_BUTTON), true, 1),
    ];

    fn parents_asked_and_raised(opened: &Opened) -> (Vec<ParentWindow>, Vec<ParentWindow>) {
        let calls = opened.mock.calls();
        let asked = calls.iter().filter_map(|call| match call {
            Call::AskAlert { parent, .. } => Some(*parent),
            _ => None,
        });
        let raised = calls.iter().filter_map(|call| match call {
            Call::RaiseAlert { parent } => Some(*parent),
            _ => None,
        });
        (asked.collect(), raised.collect())
    }

    fn press_ahead(
        opened: &Opened,
        pressed: Option<usize>,
    ) {
        if let Some(button) = pressed {
            opened.mock.press_button(button);
        }
    }

    fn quit_around_departure(
        opened: &mut Opened,
        (close, gone): (Command, Vec<String>),
    ) {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![close], cx);
            shell.request_quit(cx);
            shell.close_departed((&gone, &[]), cx);
            shell.request_quit(cx);
        });
    }

    fn quit_a_cleaned_file(
        opened: &mut Opened,
        (close, file): (Command, PaneId),
    ) -> bool {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![close], cx);
            shell.state.clear_dirty(&file);
            shell.request_quit(cx);
            shell.allow_window_close(cx)
        })
    }

    #[gpui::test]
    fn a_quit_around_a_leaving_thread_waits_for_the_pop_out_s_question(
        cx: &mut gpui::TestAppContext
    ) {
        for (pressed, deleted, quits) in HELD_QUITS {
            let mut opened = with_two_tabs(&mut *cx);
            let file = unsaved_file(&mut opened, ("t1", FILE));
            let tab = tabs(&opened)[0];
            float(&mut opened, tab);
            press_ahead(&opened, pressed);
            let gone: Vec<String> = deleted.then(|| "t1".to_owned()).into_iter().collect();
            let close = Command::ClosePane { pane: file };
            quit_around_departure(&mut opened, (close, gone));
            assert_eq!(opened.quits.get(), 0, "not before the answer");
            let (asked, raised) = parents_asked_and_raised(&opened);
            assert!(!raised.is_empty(), "brought forward");
            assert!(
                raised.iter().all(|parent| asked.contains(parent)),
                "the asker"
            );
            opened.window.run_until_parked();
            assert_eq!(opened.quits.get(), quits, "{pressed:?} {deleted}");
        }
    }

    #[gpui::test]
    fn a_quit_waits_for_a_question_whose_file_has_since_turned_clean(
        cx: &mut gpui::TestAppContext
    ) {
        for (pressed, quits) in [(None, 0), (Some(DISCARD_BUTTON), 1)] {
            let mut opened = open_started_shell(&mut *cx);
            let file = unsaved_file(&mut opened, ("t1", FILE));
            press_ahead(&opened, pressed);
            let close = Command::ClosePane { pane: file.clone() };
            let closes = quit_a_cleaned_file(&mut opened, (close, file));
            assert!(!closes, "the window stays while the question is up");
            assert_eq!(opened.quits.get(), 0, "not before the answer");
            opened.window.run_until_parked();
            assert_eq!(opened.quits.get(), quits, "{pressed:?}");
        }
    }

    #[gpui::test]
    fn saving_after_the_thread_left_writes_the_file_before_it_quits(cx: &mut gpui::TestAppContext) {
        let (mut opened, documents) = open_over_files(cx);
        let file = typed_host_file(&mut opened);
        opened.mock.press_button(SAVE_BUTTON);
        let close = Command::ClosePane { pane: file };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![close], cx);
            shell.request_quit(cx);
            documents.depart("t1");
            shell.close_departed((&["t1".to_owned()], &[]), cx);
            shell.request_quit(cx);
        });
        assert!(documents.writes().is_empty(), "not before the answer");
        assert_eq!(opened.quits.get(), 0, "not before the answer");
        opened.window.run_until_parked();
        let written: Vec<String> = documents
            .writes()
            .into_iter()
            .map(|(path, _)| path)
            .collect();
        assert_eq!(
            written,
            [HOST_FILE.to_owned()],
            "the typed text reached the file"
        );
        assert_eq!(opened.quits.get(), 1);
    }

    fn draft_kept(opened: &Opened) -> bool {
        let drafts = memory_drafts(&opened.drafts);
        drafts.get(&editor::host_uri(HOST_FILE)).is_some()
    }

    fn typed_and_paused(opened: &mut Opened) {
        typed_host_file(opened);
        opened.window.executor().advance_clock(QUIET);
        opened.window.run_until_parked();
    }

    fn by_termination(opened: &mut Opened) {
        opened.window.cx.update(gpui::App::shutdown);
    }

    #[gpui::test]
    fn text_typed_a_moment_ago_is_in_the_draft_once_the_app_is_leaving(
        cx: &mut gpui::TestAppContext
    ) {
        let cases = [by_quit, by_the_window, by_termination];
        for (case, leave) in cases.into_iter().enumerate() {
            let (mut opened, _documents) = open_over_files(cx);
            typed_host_file(&mut opened);
            assert!(!draft_kept(&opened), "case {case}: still typing");
            leave(&mut opened);
            assert!(draft_kept(&opened), "case {case}: written at once");
        }
    }

    fn unseen(opened: &mut Opened) {
        restored_unseen(opened);
    }

    fn by_the_window(opened: &mut Opened) {
        assert!(!close_window(opened), "asked first");
    }

    fn by_quit(opened: &mut Opened) {
        opened
            .shell
            .update(&mut opened.window, ShellView::request_quit);
    }

    fn by_the_gate_s_quit(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, _| {
            let quit = ShellRequest::Startup(startup::Command::Quit);
            send(&shell.requests, quit);
        });
        opened.window.run_until_parked();
    }

    type Step = fn(&mut Opened);

    #[gpui::test]
    fn discarding_on_the_way_out_leaves_no_draft_to_come_back(cx: &mut gpui::TestAppContext) {
        let cases: [(&str, Step, Step); 4] = [
            ("window", typed_and_paused, by_the_window),
            ("quit", typed_and_paused, by_quit),
            ("gate", typed_and_paused, by_the_gate_s_quit),
            ("never drawn", unseen, by_quit),
        ];
        for (case, unsaved, leave) in cases {
            let (mut opened, _documents) = open_over_files(cx);
            unsaved(&mut opened);
            assert!(draft_kept(&opened), "{case}: kept while unsaved");
            opened.mock.press_button(DISCARD_BUTTON);
            leave(&mut opened);
            opened.window.run_until_parked();
            assert!(!draft_kept(&opened), "{case}: discarded");
            by_termination(&mut opened);
            assert!(!draft_kept(&opened), "{case}: and it stays discarded");
        }
    }

    #[gpui::test]
    fn a_quit_given_up_at_a_later_question_keeps_what_was_discarded_at_the_first(
        cx: &mut gpui::TestAppContext
    ) {
        let (mut opened, _documents) = open_over_files(cx);
        typed_and_paused(&mut opened);
        by_quit(&mut opened);
        dirtied_later(&mut opened);
        answer(&mut opened, CloseChoice::Discard);
        answer(&mut opened, CloseChoice::Cancel);
        assert_eq!(opened.quits.get(), 0, "not quit");
        assert!(draft_kept(&opened), "the file is still open and unsaved");
    }
    #[gpui::test]
    fn discarding_to_close_the_main_window_closes_it_when_asked_over_a_floating_one(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let floating = float(&mut opened, tab).update(|window, _| window.window_handle());
        let floated = tab_of(&opened, tab).and_then(|tab| tab.pane_ids().first().cloned());
        let main = opened.window.update(|window, _| window.window_handle());
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.state.mark_dirty(floated.expect("the floated pane"));
        });
        opened.mock.press_button(DISCARD_BUTTON);
        assert!(!close_window(&mut opened), "asked first");
        let left = cx.update(|cx| cx.windows());
        assert!(!left.contains(&main), "the main window closed");
        assert!(
            !left.contains(&floating),
            "its floating window docked before the pages closed"
        );
    }
}

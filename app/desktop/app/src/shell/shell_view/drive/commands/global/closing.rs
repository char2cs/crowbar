use gpui::Context;
use layout::Command;
use protocol::PaneId;

use crate::panes::strip::tracking::dirty::close_guard::dirty_among;
use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;
use crate::shell::dialogs::prompt::unsaved::dialog::pending_close::PendingClose;
use crate::shell::dialogs::prompt::unsaved::dialog::unsaved_dialog;
use crate::shell::dialogs::prompt::unsaved::queue::close_queue::CloseQueue;
use crate::shell::dialogs::prompt::unsaved::queue::close_request::CloseRequest;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::commands::global::closing::naming::names_of;

mod answering;
mod naming;
mod saving;
#[cfg(test)]
mod test_support;

impl ShellView {
    pub(crate) fn apply_guarded(
        &mut self,
        commands: Vec<Command>,
        cx: &mut Context<'_, Self>,
    ) {
        self.guard(Closing::Panes(commands).into(), cx);
    }

    pub(super) fn apply_closing(
        &mut self,
        closing: &Closing,
    ) {
        let commands = closing.commands().to_vec();
        if matches!(closing, Closing::Departed(_) | Closing::Withdrawn(_)) {
            return self.state.apply_unasked(commands);
        }
        self.state.apply(commands);
    }

    pub(crate) fn guard(
        &mut self,
        request: CloseRequest,
        cx: &mut Context<'_, Self>,
    ) {
        if self.unsaved_in(&request.closing).is_empty() {
            self.apply_closing(&request.closing);
            self.refresh(cx);
            return;
        }
        self.enqueue(request, cx);
    }

    pub(crate) fn allow_window_close(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        if self.closes.current().is_none() && self.unsaved_in(&Closing::Window).is_empty() {
            self.close_web_views(cx);
            return true;
        }
        self.enqueue(Closing::Window.into(), cx);
        self.raise_question();
        false
    }

    fn close_web_views(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let floating = self.state.layout().floating();
        let docked: Vec<Command> = floating.map(|tab| Command::DockTab { tab }).collect();
        if !docked.is_empty() {
            self.state.apply_from_strip(docked);
            self.refresh(cx);
        }
        self.state.close_web_views();
    }

    pub(crate) fn request_quit(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.closes.current().is_none() && self.unsaved_in(&Closing::Quit).is_empty() {
            return (self.ports.quit)(cx);
        }
        self.enqueue(Closing::Quit.into(), cx);
        self.raise_question();
    }

    pub(crate) fn quit_on_signal(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.dismiss_question();
        self.closes = CloseQueue::default();
        (self.ports.quit)(cx);
    }

    fn dismiss_question(&self) {
        let asking = self.closes.current().map(|_| self.closing_seat());
        let Some(parent) = asking.and_then(|seat| self.parent_of(seat)) else {
            return;
        };
        if let Err(error) = self.state.host().desktop().dismiss(parent) {
            tracing::warn!(%error, "the open question could not be ended");
        }
    }

    fn raise_question(&self) {
        let asking = self.closes.current().map(|_| self.closing_seat());
        let Some(parent) = asking.and_then(|seat| self.parent_of(seat)) else {
            return;
        };
        if let Err(error) = self.state.host().desktop().raise(parent) {
            tracing::warn!(%error, "the open question could not be brought forward");
        }
    }

    fn unsaved_in(
        &self,
        closing: &Closing,
    ) -> Vec<PaneId> {
        let flags = self.state.dirty();
        match closing {
            Closing::Window | Closing::Quit => flags.all(),
            _ => dirty_among(self.state.layout(), closing.commands(), &flags),
        }
    }

    fn enqueue(
        &mut self,
        request: CloseRequest,
        cx: &mut Context<'_, Self>,
    ) {
        let unsaved = self.unsaved_in(&request.closing);
        self.source.native().editors().keep_drafts(&unsaved, cx);
        if self.closes.current().is_some_and(PendingClose::is_saving) {
            send(&self.requests, ShellRequest::ResumeClosing);
        }
        if !matches!(request.closing, Closing::Departed(_)) {
            self.give_up_on_pages(cx);
        }
        if let Some(asked) = self.closes.add(request) {
            self.state
                .bring_into_view(asked.closing.commands(), &asked.gone);
            return self.refresh(cx);
        }
        self.ask_first(cx);
    }

    fn ask_first(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(saved) = self.ask_next(cx) {
            tracing::warn!(?saved, "a close with unsaved work was found already saved");
        }
    }

    fn ask_next(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Option<Closing> {
        let request = self.closes.next()?;
        let dirty = self.unsaved_in(&request.closing);
        if dirty.is_empty() {
            return Some(request.closing);
        }
        self.state
            .bring_into_view(request.closing.commands(), &request.gone);
        self.refresh(cx);
        self.ask_before_closing(PendingClose::new(request.closing, dirty), cx);
        None
    }

    fn ask_before_closing(
        &mut self,
        pending: PendingClose,
        cx: &mut Context<'_, Self>,
    ) {
        let names = names_of(pending.dirty(), (self.state.layout(), &self.state.titles()));
        self.closes.hold(pending);
        cx.notify();
        let request = unsaved_dialog::native_request(&names);
        let choice = |pressed| Some(ShellRequest::Closing(unsaved_dialog::choice_of(pressed)));
        self.ask_natively(self.closing_seat(), request, choice);
    }
}

#[cfg(test)]
mod tests {

    use super::*;
    use crate::shell::dialogs::prompt::unsaved::queue::close_choice::CloseChoice;
    use crate::shell::shell_view::drive::commands::global::closing::test_support::{
        FILE, HOST_FILE, alerts_asked, answer, open, open_over_files, typed_host_file,
        unsaved_file, untitled_typed,
    };
    use crate::shell::shell_view::pips::test_support::{
        float, floating_count, tabs, with_two_tabs,
    };
    use crate::shell::shell_view::test_support::{Opened, open_shell, open_started_shell};
    use crate::shell::window::lifecycle::app_menu;

    fn web_views(opened: &mut Opened) -> usize {
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.state.host().web_view_count()
        })
    }

    #[gpui::test]
    fn a_window_allowed_to_close_has_destroyed_its_web_views(cx: &mut gpui::TestAppContext) {
        let mut opened = open_shell(cx);
        assert!(web_views(&mut opened) > 0, "the chat page");
        let allowed = opened
            .shell
            .update(&mut opened.window, ShellView::allow_window_close);
        assert!(allowed);
        assert_eq!(
            web_views(&mut opened),
            0,
            "gone while their parent window still exists"
        );
    }

    #[gpui::test]
    fn closing_a_chat_with_an_unsaved_file_in_its_ide_asks_first(cx: &mut gpui::TestAppContext) {
        let mut opened = open_shell(cx);
        let chat = opened.pane.clone();
        let file = unsaved_file(&mut opened, ("t1", FILE));
        let close = Command::ClosePane { pane: chat.clone() };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![close], cx);
        });
        let asking = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.closes.current().is_some());
        assert!(asking, "the dialog is open");
        let kept = [&chat, &file].map(|pane| open(&opened, pane));
        assert_eq!(kept, [true, true], "both panes still there");
    }

    fn close_then_lose(
        opened: &mut Opened,
        (pane, chat): (&PaneId, &str),
    ) {
        let close = Command::ClosePane { pane: pane.clone() };
        let gone = [chat.to_owned()];
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![close], cx);
            shell.close_departed((&gone, &[]), cx);
        });
    }

    #[gpui::test]
    fn a_second_question_waits_and_each_answer_closes_only_what_it_was_asked_about(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let first = unsaved_file(&mut opened, ("t1", FILE));
        opened.shell.update(&mut opened.window, |shell, _| {
            crate::system::test_support::open_chat_beside(&mut shell.state, "t2");
        });
        let second = unsaved_file(&mut opened, ("t2", "src/b.rs"));
        let before = alerts_asked(&opened);
        close_then_lose(&mut opened, (&first, "t2"));
        assert_eq!(alerts_asked(&opened) - before, 1, "one question at a time");
        answer(&mut opened, CloseChoice::Discard);
        let left = [&first, &second].map(|pane| open(&opened, pane));
        assert_eq!(left, [false, true], "only what was asked about");
        assert_eq!(alerts_asked(&opened) - before, 2, "then the next");
        answer(&mut opened, CloseChoice::Discard);
        assert!(!open(&opened, &second), "its own answer closes it");
    }

    #[gpui::test]
    fn a_waiting_question_with_nothing_unsaved_left_runs_without_asking(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let chat = opened.pane.clone();
        let file = unsaved_file(&mut opened, ("t1", FILE));
        let before = alerts_asked(&opened);
        close_then_lose(&mut opened, (&file, "t1"));
        answer(&mut opened, CloseChoice::Discard);
        assert_eq!(
            alerts_asked(&opened) - before,
            1,
            "nothing left to ask about"
        );
        assert!(!open(&opened, &chat), "the departed chat still closed");
    }

    type QuitCase = (Option<&'static str>, Option<CloseChoice>, [usize; 3]);

    const QUITS: [QuitCase; 3] = [
        (None, None, [0, 1, 1]),
        (Some("t1"), Some(CloseChoice::Cancel), [1, 0, 0]),
        (Some("t1"), Some(CloseChoice::Discard), [1, 0, 1]),
    ];

    fn quit_with(
        (unsaved, choice): (Option<&str>, Option<CloseChoice>),
        cx: &mut gpui::TestAppContext,
    ) -> [usize; 3] {
        let mut opened = open_started_shell(cx);
        unsaved.map(|chat| unsaved_file(&mut opened, (chat, FILE)));
        let before = alerts_asked(&opened);
        opened
            .shell
            .update(&mut opened.window, ShellView::request_quit);
        let (asked, at_once) = (alerts_asked(&opened) - before, opened.quits.get());
        if let Some(choice) = choice {
            answer(&mut opened, choice);
        }
        [asked, at_once, opened.quits.get()]
    }

    #[gpui::test]
    fn quitting_asks_what_closing_the_window_asks_and_quits_only_once_it_resolves(
        cx: &mut gpui::TestAppContext
    ) {
        for (unsaved, choice, expected) in QUITS {
            let seen = quit_with((unsaved, choice), cx);
            assert_eq!(seen, expected, "asked, quit at once, quit: {choice:?}");
        }
    }

    #[gpui::test]
    fn cmd_q_asks_about_unsaved_work_before_it_quits(cx: &mut gpui::TestAppContext) {
        let mut opened = open_started_shell(cx);
        let window = opened.window.update(|window, _| window.window_handle());
        let window = window.downcast::<ShellView>().expect("the shell window");
        opened.window.update(|_, cx| app_menu::install(cx, window));
        untitled_typed(&mut opened);
        let before = alerts_asked(&opened);
        opened.window.simulate_keystrokes("cmd-q");
        opened.window.run_until_parked();
        assert_eq!(alerts_asked(&opened) - before, 1, "asked first");
        assert_eq!(opened.quits.get(), 0, "the dialog was cancelled");
    }

    #[gpui::test]
    fn a_quit_waits_behind_the_question_already_asked(cx: &mut gpui::TestAppContext) {
        let mut opened = open_started_shell(cx);
        let file = unsaved_file(&mut opened, ("t1", FILE));
        let before = alerts_asked(&opened);
        let close = Command::ClosePane { pane: file.clone() };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![close], cx);
            shell.request_quit(cx);
        });
        assert_eq!(alerts_asked(&opened) - before, 1, "the first only");
        answer(&mut opened, CloseChoice::Discard);
        assert_eq!(
            opened.quits.get(),
            1,
            "nothing unsaved is left to ask about"
        );
    }

    #[gpui::test]
    fn a_signal_during_a_question_quits_without_an_answer_and_keeps_the_draft(
        cx: &mut gpui::TestAppContext
    ) {
        let (mut opened, _documents) = open_over_files(cx);
        let file = typed_host_file(&mut opened);
        let before = alerts_asked(&opened);
        let close = Command::ClosePane { pane: file };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![close], cx);
            shell.request_quit(cx);
            shell.quit_on_signal(cx);
        });
        assert_eq!(opened.quits.get(), 1, "no answer awaited");
        let dismissed = |call: &&webview::Call| matches!(call, webview::Call::DismissAlerts { .. });
        assert_eq!(opened.mock.calls().iter().filter(dismissed).count(), 1);
        opened.window.run_until_parked();
        assert_eq!(alerts_asked(&opened) - before, 1, "nothing more is asked");
        opened.window.cx.update(gpui::App::shutdown);
        let drafts = crate::system::test_support::memory_drafts(&opened.drafts);
        assert!(drafts.get(&editor::host_uri(HOST_FILE)).is_some());
    }

    fn space_of(
        opened: &mut Opened,
        pane: &PaneId,
    ) -> Option<String> {
        opened.shell.update(&mut opened.window, |shell, _| {
            let tab = shell.state.layout().tab_of(pane);
            tab.map(|tab| tab.space().to_owned())
        })
    }

    fn guard_departed(
        shell: &mut ShellView,
        (close, gone): (Command, Vec<String>),
        cx: &mut Context<'_, ShellView>,
    ) {
        let closing = Closing::Departed(vec![close]);
        shell.guard(CloseRequest { closing, gone }, cx);
    }

    #[gpui::test]
    fn a_repeated_close_still_takes_its_tabs_out_of_the_spaces_it_left(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        unsaved_file(&mut opened, ("t1", FILE));
        let chat = opened.pane.clone();
        let close = Command::ClosePane { pane: chat.clone() };
        let left = space_of(&mut opened, &chat).expect("the chat has a tab");
        opened.space.select("p2");
        opened.shell.update(&mut opened.window, |shell, cx| {
            guard_departed(shell, (close.clone(), Vec::new()), cx);
            guard_departed(shell, (close, vec![left]), cx);
        });
        assert_eq!(space_of(&mut opened, &chat).as_deref(), Some("p2"));
    }

    fn pages_created(opened: &Opened) -> usize {
        let created = |call: &&webview::Call| matches!(call, webview::Call::Create { .. });
        opened.mock.calls().iter().filter(created).count()
    }

    #[gpui::test]
    fn closing_the_window_docks_a_floating_tab_so_no_page_opens_once_the_pages_closed(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        let closed = opened
            .shell
            .update(&mut opened.window, ShellView::allow_window_close);
        assert!(closed, "nothing unsaved holds the window");
        let created = pages_created(&opened);
        opened.window.update(|window, _| window.activate_window());
        opened.window.run_until_parked();
        assert_eq!(
            pages_created(&opened),
            created,
            "the main window's activation opened no page"
        );
        assert_eq!(floating_count(&opened), 0, "docked before the pages closed");
    }
}

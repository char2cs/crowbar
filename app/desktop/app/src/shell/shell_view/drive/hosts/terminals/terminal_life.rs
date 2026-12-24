use std::rc::Rc;

use gpui::{Context, FocusHandle, Focusable, Subscription, Window};
use layout::Command;
use protocol::{PaneId, PaneState};
use ptysession::Report;
use ui::{ToastContent, ToastKind};

use crate::panes::surface::terminals::session::terminal_ids::SESSION_KEY;
use crate::shell::inbox::signal::logged::emit;
use crate::shell::shell_view::ShellView;
use crate::shell::window::notice::notice_key::NoticeKey;

use super::session_event::SessionEvent;

const UNAVAILABLE: &str = "Terminal unavailable";
const TRY_AGAIN: &str = "Could not start the terminal. Try reopening the tab.";
const NOT_STOPPED: &str = "Stop the closed terminal";

impl ShellView {
    pub(crate) fn on_terminal_session(
        &mut self,
        (pane, report): (&PaneId, Report),
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(content) = notice_of(&report) {
            self.show_toast(NoticeKey::Terminal, content, cx);
        }
        match report {
            Report::Bound(session) => self.remember_session(pane, &session),
            Report::Gone => self.close_terminal(pane, cx),
            Report::Failed(reason) => emit(&SessionEvent::NotStarted { reason: &reason }),
            Report::StopFailed(words) => emit(&SessionEvent::KeptRunning { words: &words }),
        }
    }

    pub(super) fn close_terminal(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.close_pane(pane.clone());
        self.refresh(cx);
    }

    pub(crate) fn watch_pane_keyboards(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let terminals = self.watch_keyboard::<terminalview::TerminalView>(cx);
        let editors = self.watch_keyboard::<editorview::EditorView>(cx);
        self.subscriptions.extend([terminals, editors]);
    }

    fn watch_keyboard<V: Focusable>(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> Subscription {
        let panes = Rc::clone(&self.watches.pane_keyboards);
        cx.observe_new::<V>(move |view, _, cx| {
            let mut panes = panes.borrow_mut();
            panes.retain(|held| held.upgrade().is_some());
            panes.push(view.focus_handle(cx).downgrade());
        })
    }

    pub(crate) fn on_keyboard_lost(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let root = self.focus.clone();
        self.keyboard_back_to(&root, window, cx);
    }

    pub(crate) fn keyboard_lost_in(
        root: FocusHandle
    ) -> impl FnOnce(&mut Self, &mut Window, &mut Context<'_, Self>) {
        move |shell, window, cx| shell.keyboard_back_to(&root, window, cx)
    }

    fn keyboard_back_to(
        &mut self,
        root: &FocusHandle,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let lost = window.focused(cx);
        window.focus(root, cx);
        self.hand_keyboard_on(lost, window, cx);
    }

    fn hand_keyboard_on(
        &mut self,
        lost: Option<FocusHandle>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let panes = self.watches.pane_keyboards.borrow();
        let was_a_pane = lost.is_some_and(|lost| panes.iter().any(|held| *held == lost));
        drop(panes);
        if was_a_pane {
            self.hand_keyboard_to_heir(window, cx);
        }
    }

    fn hand_keyboard_to_heir(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let seat = self.seat_of_window(window);
        let showing = self.state.showing_in(seat);
        let heir = showing.and_then(layout::Tab::focused).cloned();
        if let Some(heir) = heir.filter(|_| !self.covered(cx)) {
            self.source.native().focus(&heir, window, cx);
        }
    }

    fn remember_session(
        &mut self,
        pane: &PaneId,
        session: &str,
    ) {
        let Some(instance) = self.state.layout().pane(pane) else {
            return;
        };
        let mut fields = instance
            .state
            .as_value()
            .as_object()
            .cloned()
            .unwrap_or_default();
        fields.insert(SESSION_KEY.to_owned(), serde_json::Value::from(session));
        let Ok(state) = PaneState::new(serde_json::Value::Object(fields)) else {
            return;
        };
        let pane = pane.clone();
        self.state
            .apply(vec![Command::SetPaneState { pane, state }]);
    }
}

fn notice_of(report: &Report) -> Option<ToastContent> {
    let notice = match report {
        Report::Failed(_) => ToastContent::new(ToastKind::Error, TRY_AGAIN).titled(UNAVAILABLE),
        Report::StopFailed(words) => {
            ToastContent::new(ToastKind::Error, words.clone()).titled(NOT_STOPPED)
        },
        Report::Bound(_) | Report::Gone => return None,
    };
    Some(notice)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::TERMINAL;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::test_support::{
        Opened, open_shell_over, panes_of, with_terminal,
    };

    #[gpui::test]
    fn a_shell_that_exits_closes_its_tab(cx: &mut TestAppContext) {
        let (mut opened, terminal) = with_terminal(cx);
        let left = opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.on_terminal((&terminal, terminalview::Event::Exited(0)), window, cx);
                panes_of(shell, TERMINAL)
            });
        assert!(left.is_empty(), "{left:?}");
    }

    #[gpui::test]
    fn a_saved_session_that_ended_unseen_closes_its_tab(cx: &mut TestAppContext) {
        let (mut opened, terminal) = with_terminal(cx);
        let left = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.on_terminal_session((&terminal, Report::Gone), cx);
            panes_of(shell, TERMINAL)
        });
        assert!(left.is_empty(), "{left:?}");
    }

    #[test]
    fn a_terminal_that_cannot_start_or_stop_is_told_in_develop_s_words() {
        let error = |text: &str, title: &str| {
            Some(ToastContent::new(ToastKind::Error, text.to_owned()).titled(title.to_owned()))
        };
        let cases = [
            (Report::Failed("500".into()), error(TRY_AGAIN, UNAVAILABLE)),
            (
                Report::StopFailed("injected".into()),
                error("injected", NOT_STOPPED),
            ),
            (Report::Bound("s1".into()), None),
            (Report::Gone, None),
        ];
        for (report, notice) in cases {
            assert_eq!(notice_of(&report), notice, "{report:?}");
        }
    }

    #[gpui::test]
    fn a_bound_session_is_saved_with_its_pane_for_the_next_start(cx: &mut TestAppContext) {
        let (mut opened, terminal) = with_terminal(cx);
        let saved = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.on_terminal_session((&terminal, Report::Bound("s9".into())), cx);
            let instance = shell.state.layout().pane(&terminal).cloned();
            instance.and_then(|i| i.state.as_value().get(SESSION_KEY).cloned())
        });
        assert_eq!(saved, Some(serde_json::json!("s9")));
    }

    fn keyboard(opened: &mut Opened) -> Option<FocusHandle> {
        opened.window.run_until_parked();
        opened.window.update(|window, cx| window.focused(cx))
    }

    fn second_terminal(opened: &mut Opened) -> PaneId {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.new_terminal(window, cx);
            panes_of(shell, TERMINAL).remove(1)
        })
    }

    fn exit(
        opened: &mut Opened,
        pane: &PaneId,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_terminal((pane, terminalview::Event::Exited(0)), window, cx);
        });
    }

    #[gpui::test]
    fn the_terminal_left_behind_by_the_focused_one_takes_the_keyboard(cx: &mut TestAppContext) {
        let (mut opened, _first) = with_terminal(cx);
        let firsts = keyboard(&mut opened);
        let second = second_terminal(&mut opened);
        let seconds = keyboard(&mut opened);
        assert!(firsts.is_some() && firsts != seconds, "typing goes there");
        exit(&mut opened, &second);
        assert_eq!(keyboard(&mut opened), firsts, "and then here");
    }

    #[gpui::test]
    fn a_terminal_ending_in_the_background_moves_no_keyboard(cx: &mut TestAppContext) {
        let (mut opened, first) = with_terminal(cx);
        second_terminal(&mut opened);
        opened.window.run_until_parked();
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            window.focus(&shell.focus, cx);
        });
        let held = keyboard(&mut opened);
        exit(&mut opened, &first);
        assert_eq!(keyboard(&mut opened), held, "not taken");
    }

    #[gpui::test]
    fn an_editor_left_behind_by_the_focused_terminal_takes_the_keyboard(cx: &mut TestAppContext) {
        const FILE: &str = "/etc/a.rs";
        let documents = Rc::new(crate::system::test_support::FakeDocuments::default());
        documents.loading("t1");
        documents.holding(FILE, "text");
        let mut opened = open_shell_over(cx, &documents);
        opened.shell.update(&mut opened.window, |shell, cx| {
            let mut spec = PaneSpec::editor("t1", FILE).unwrap();
            let state = serde_json::json!({"path": FILE, "absolute": true});
            spec.state = PaneState::new(state).unwrap();
            shell.open_spec(Ok(spec), cx);
        });
        let shell = opened.shell.clone();
        opened.window.run_until_parked();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            let pane = shell
                .state
                .showing()
                .and_then(layout::Tab::focused)
                .cloned();
            shell.source.native().focus(&pane.unwrap(), window, cx);
        });
        let editors = keyboard(&mut opened);
        let terminal = shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.new_terminal(window, cx);
            panes_of(shell, TERMINAL).remove(0)
        });
        assert_ne!(keyboard(&mut opened), editors, "typing left the file");
        exit(&mut opened, &terminal);
        assert_eq!(keyboard(&mut opened), editors, "and returns");
    }

    #[gpui::test]
    fn a_box_that_closes_hands_no_keyboard_to_a_terminal(cx: &mut TestAppContext) {
        let (mut opened, _terminal) = with_terminal(cx);
        let terminals = keyboard(&mut opened);
        let boxed = opened.window.update(|window, cx| {
            let boxed = cx.focus_handle();
            window.focus(&boxed, cx);
            boxed
        });
        opened.window.run_until_parked();
        drop(boxed);
        opened.shell.update(&mut opened.window, |_, cx| cx.notify());
        assert_ne!(keyboard(&mut opened), terminals, "nobody chose it");
    }
}

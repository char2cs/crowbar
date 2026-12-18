use std::sync::Arc;
use std::sync::mpsc::Sender;
use std::time::Duration;

use gpui::{AnyWindowHandle, App, AsyncApp, Keystroke, Window};

use crate::shell::shell_view::ShellView;
use crate::system::adapters::storage::disk_files::DiskFiles;
use crate::system::automation::drive::driven_clock::DrivenClock;
use crate::system::automation::drive::outcome::Outcome;
use crate::system::automation::drive::pane;
use crate::system::automation::input::keyboard::input;
use crate::system::automation::input::keyboard::page_key;
use crate::system::automation::input::menu;
use crate::system::automation::input::pointer::mouse;
use crate::system::automation::report::snapshot;
use crate::system::automation::report::wire::job::Job;
use crate::system::automation::report::wire::request::Request;

const NOT_THE_SHELL: &str = "the driven window is not the shell";

#[derive(Debug)]
pub(crate) struct Driver {
    window: AnyWindowHandle,
    clock: Arc<DrivenClock>,
}

impl Driver {
    pub(crate) fn new(
        window: AnyWindowHandle,
        clock: Arc<DrivenClock>,
    ) -> Self {
        Self { window, clock }
    }

    pub(crate) fn serve(
        self,
        jobs: async_channel::Receiver<Job>,
        cx: &App,
    ) {
        cx.spawn(async move |cx| self.pump(&jobs, cx).await)
            .detach();
    }

    async fn pump(
        &self,
        jobs: &async_channel::Receiver<Job>,
        cx: &mut AsyncApp,
    ) {
        while let Ok(job) = jobs.recv().await {
            self.answer(job, cx);
        }
    }

    fn answer(
        &self,
        job: Job,
        cx: &AsyncApp,
    ) {
        cx.update(|cx| self.execute(job.request, &job.reply, cx));
    }

    pub(crate) fn execute(
        &self,
        request: Request,
        reply: &Sender<Outcome>,
        cx: &mut App,
    ) {
        match request {
            Request::PaneQuery { pane, label } => {
                let sink = reply.clone();
                let ask = |handle: &webview::Handle| pane::query(handle, &label, sink);
                self.ask_pane((&pane, reply), cx, ask);
            },
            Request::PaneEval { pane, script } => {
                let sink = reply.clone();
                let ask = |handle: &webview::Handle| pane::eval(handle, &script, sink);
                self.ask_pane((&pane, reply), cx, ask);
            },
            Request::Keys { chord } => self.chord(&chord, reply, cx),
            Request::Click(click) => finish(reply, mouse::click(self.window, &click, cx)),
            Request::Drag(drag) => finish(reply, mouse::drag(self.window, &drag, cx)),
            Request::ClipboardSet(set) => finish(reply, set.write(&DiskFiles::default(), cx)),
            Request::Menu { path } => finish(reply, menu::activate(&path, cx)),
            Request::Type { text } => self.press(input::typed(&text), reply, cx),
            Request::ClockAdvance { millis } => {
                self.clock.advance(Duration::from_millis(millis));
                cx.refresh_windows();
                finish(reply, Outcome::Done);
            },
            Request::Snapshot => {
                let taken = snapshot::of_window(self.window, cx);
                finish(
                    reply,
                    taken.map_or_else(Outcome::failed, |taken| Outcome::Snapshot(Box::new(taken))),
                );
            },
            Request::Quit => {
                cx.quit();
                finish(reply, Outcome::Done);
            },
            Request::Ready => finish(reply, Outcome::Done),
        }
    }

    fn chord(
        &self,
        chord: &str,
        reply: &Sender<Outcome>,
        cx: &mut App,
    ) {
        match input::keystroke(chord) {
            Some(stroke) => self.press(vec![stroke], reply, cx),
            None => finish(
                reply,
                Outcome::failed(format!("{chord:?} is not a key chord")),
            ),
        }
    }

    fn ask_pane(
        &self,
        (pane, reply): (&str, &Sender<Outcome>),
        cx: &mut App,
        ask: impl FnOnce(&webview::Handle) -> webview::Result<()>,
    ) {
        let asked = self
            .window
            .update(cx, |root, _, cx| start_ask(root, pane, cx, ask));
        let refusal = match asked {
            Ok(Ok(())) => None,
            Ok(Err(outcome)) => Some(outcome),
            Err(error) => Some(Outcome::failed(error)),
        };
        if let Some(outcome) = refusal {
            finish(reply, outcome);
        }
    }

    fn press(
        &self,
        strokes: Vec<Keystroke>,
        reply: &Sender<Outcome>,
        cx: &mut App,
    ) {
        let sent = self.window.update(cx, |root, window, cx| {
            let unhandled = dispatch_all(strokes, window, cx);
            page_key::deliver(&root, &unhandled, reply, cx);
        });
        if let Err(error) = sent {
            finish(reply, Outcome::failed(error));
        }
    }
}

fn start_ask(
    root: gpui::AnyView,
    pane: &str,
    cx: &App,
    ask: impl FnOnce(&webview::Handle) -> webview::Result<()>,
) -> Result<(), Outcome> {
    let Ok(shell) = root.downcast::<ShellView>() else {
        return Err(Outcome::failed(NOT_THE_SHELL));
    };
    let id = protocol::PaneId::new(pane).map_err(Outcome::failed)?;
    let handle = shell
        .read(cx)
        .pane_host()
        .handle(&id)
        .map_err(Outcome::failed)?;
    ask(handle).map_err(Outcome::failed)
}

fn finish(
    reply: &Sender<Outcome>,
    outcome: Outcome,
) {
    if reply.send(outcome).is_err() {
        tracing::debug!("a driver client left before its answer");
    }
}

fn dispatch_all(
    strokes: Vec<Keystroke>,
    window: &mut Window,
    cx: &mut App,
) -> Vec<Keystroke> {
    strokes
        .into_iter()
        .filter(|stroke| !window.dispatch_keystroke(stroke.clone(), cx))
        .collect()
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{
        Context, FocusHandle, InteractiveElement as _, IntoElement, Render, Styled as _,
        TestAppContext, Window, div,
    };

    use super::*;
    use crate::shell::ports::device::clock::Clock as _;

    type Heard = Rc<RefCell<Vec<(String, Option<String>)>>>;

    struct Probe {
        focus: FocusHandle,
        heard: Heard,
    }

    impl Render for Probe {
        fn render(
            &mut self,
            _: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div()
                .size_full()
                .track_focus(&self.focus)
                .on_key_down(cx.listener(|probe, event, _, _| probe.record(event)))
        }
    }

    impl Probe {
        fn record(
            &self,
            event: &gpui::KeyDownEvent,
        ) {
            let stroke = &event.keystroke;
            self.heard
                .borrow_mut()
                .push((stroke.key.clone(), stroke.key_char.clone()));
        }
    }

    struct Rig {
        driver: Driver,
        clock: Arc<DrivenClock>,
        heard: Heard,
    }

    fn rig(cx: &mut TestAppContext) -> Rig {
        let heard = Rc::new(RefCell::new(Vec::new()));
        let seen = Rc::clone(&heard);
        let window = cx.add_window(move |window, cx| {
            let focus = cx.focus_handle();
            window.focus(&focus, cx);
            Probe { focus, heard: seen }
        });
        let clock = Arc::new(DrivenClock::default());
        Rig {
            driver: Driver::new(window.into(), Arc::clone(&clock)),
            clock,
            heard,
        }
    }

    fn close_windows(cx: &mut App) {
        for window in cx.windows() {
            window
                .update(cx, |_, window, _| window.remove_window())
                .unwrap_or_default();
        }
    }

    fn run(
        cx: &mut TestAppContext,
        rig: &Rig,
        request: Request,
    ) -> Outcome {
        let (reply, answer) = std::sync::mpsc::channel();
        cx.update(|cx| rig.driver.execute(request, &reply, cx));
        answer.try_recv().unwrap()
    }

    #[gpui::test]
    fn keys_and_text_reach_the_window_as_keystrokes(cx: &mut TestAppContext) {
        let rig = rig(cx);
        let keys = Request::Keys {
            chord: "enter".into(),
        };
        assert_eq!(run(cx, &rig, keys), Outcome::Done, "keys");
        let text = Request::Type { text: "hi".into() };
        assert_eq!(run(cx, &rig, text), Outcome::Done, "type");
        assert_eq!(
            *rig.heard.borrow(),
            [
                ("enter".to_owned(), Some("\n".to_owned())),
                ("h".to_owned(), Some("h".to_owned())),
                ("i".to_owned(), Some("i".to_owned())),
            ]
        );
    }

    #[gpui::test]
    fn a_click_on_an_id_that_is_not_rendered_is_an_error_outcome(cx: &mut TestAppContext) {
        let rig = rig(cx);
        let click = Request::Click(crate::system::automation::input::pointer::click::Click {
            target: "go".into(),
            button: crate::system::automation::input::pointer::click_button::ClickButton::Left,
            count: None,
        });
        let outcome = run(cx, &rig, click);
        assert_eq!(outcome, Outcome::failed("\"go\" is not rendered"));
    }

    #[gpui::test]
    fn a_drag_between_ids_that_are_not_rendered_and_a_menu_that_is_not_there_are_errors(
        cx: &mut TestAppContext
    ) {
        let rig = rig(cx);
        let drag = Request::Drag(crate::system::automation::input::pointer::drag::Drag {
            from: "a".into(),
            to: "b".into(),
        });
        let menu = Request::Menu {
            path: vec!["File".into(), "Open".into()],
        };
        assert_eq!(
            run(cx, &rig, drag),
            Outcome::failed("\"a\" is not rendered")
        );
        assert!(matches!(run(cx, &rig, menu), Outcome::Failed { .. }));
    }

    #[gpui::test]
    fn a_chord_that_is_not_one_is_an_error_outcome(cx: &mut TestAppContext) {
        let rig = rig(cx);
        let bad = Request::Keys {
            chord: "mod+".into(),
        };
        assert!(matches!(run(cx, &rig, bad), Outcome::Failed { .. }));
        assert!(rig.heard.borrow().is_empty(), "nothing pressed");
    }

    #[gpui::test]
    fn the_clipboard_is_written_with_text_and_refused_without_a_source(cx: &mut TestAppContext) {
        let rig = rig(cx);
        let set = |text: Option<&str>| {
            serde_json::from_value::<Request>(
                serde_json::json!({"op": "clipboard.set", "text": text}),
            )
            .unwrap()
        };
        assert_eq!(run(cx, &rig, set(Some("pasted"))), Outcome::Done, "set");
        let held = cx.update(|cx| cx.read_from_clipboard().and_then(|item| item.text()));
        assert_eq!(held.as_deref(), Some("pasted"));
        assert!(matches!(run(cx, &rig, set(None)), Outcome::Failed { .. }));
    }

    #[gpui::test]
    fn the_clock_moves_only_when_told_to(cx: &mut TestAppContext) {
        let rig = rig(cx);
        let before = rig.clock.instant();
        let advance = Request::ClockAdvance { millis: 60_000 };
        assert_eq!(run(cx, &rig, advance), Outcome::Done, "advance");
        assert!(
            rig.clock.instant() >= before + Duration::from_secs(60),
            "advanced"
        );
        assert_eq!(run(cx, &rig, Request::Ready), Outcome::Done, "ready");
    }

    #[gpui::test]
    fn a_closed_window_is_an_error_outcome(cx: &mut TestAppContext) {
        let rig = rig(cx);
        cx.update(close_windows);
        cx.run_until_parked();
        let outcome = run(cx, &rig, Request::Type { text: "x".into() });
        assert!(matches!(outcome, Outcome::Failed { .. }), "{outcome:?}");
    }

    #[gpui::test]
    fn a_pane_request_to_a_window_that_is_not_the_shell_is_an_error_outcome(
        cx: &mut TestAppContext
    ) {
        let rig = rig(cx);
        let requests = [
            Request::PaneQuery {
                pane: "p1".into(),
                label: "Send".into(),
            },
            Request::PaneEval {
                pane: "p1".into(),
                script: "1".into(),
            },
        ];
        for request in requests {
            let outcome = run(cx, &rig, request.clone());
            assert!(matches!(outcome, Outcome::Failed { .. }), "{request:?}");
        }
    }

    #[gpui::test]
    fn served_jobs_are_executed_on_the_app_and_answered(cx: &mut TestAppContext) {
        let rig = rig(cx);
        let (sender, receiver) = async_channel::unbounded();
        cx.update(|cx| rig.driver.serve(receiver, cx));
        let (reply, answer) = std::sync::mpsc::channel();
        sender
            .send_blocking(Job {
                request: Request::Type { text: "z".into() },
                reply,
            })
            .unwrap();
        cx.run_until_parked();
        assert_eq!(answer.try_recv().unwrap(), Outcome::Done, "answered");
        assert_eq!(rig.heard.borrow().len(), 1, "pressed");
    }

    #[gpui::test]
    fn a_snapshot_of_a_window_that_is_not_the_shell_is_an_error_outcome(cx: &mut TestAppContext) {
        let rig = rig(cx);
        let outcome = run(cx, &rig, Request::Snapshot);
        assert!(matches!(outcome, Outcome::Failed { .. }), "{outcome:?}");
    }

    #[gpui::test]
    fn a_snapshot_of_the_shell_names_the_screen_the_lost_spaces_leave(cx: &mut TestAppContext) {
        let opened = crate::shell::shell_view::test_support::open_shell(cx);
        let window = cx.update(|cx| cx.windows()[0]);
        let driver = Driver::new(window, Arc::new(DrivenClock::default()));
        let (reply, answer) = std::sync::mpsc::channel();
        cx.update(|cx| driver.execute(Request::Snapshot, &reply, cx));
        let text = serde_json::to_value(answer.try_recv().unwrap()).unwrap();
        assert_eq!(text["status"], "snapshot");
        assert_eq!(text["screen"], "spaces-failed");
        assert_eq!(text["theme"], "light");
        for field in ["spaces", "tree", "tabs", "panes", "files", "targets"] {
            assert!(text[field].is_array(), "{field}");
        }
        assert!(text["sidebar"]["visible"].is_boolean(), "sidebar");
        drop(opened);
    }

    #[gpui::test]
    fn text_the_window_leaves_unhandled_is_replayed_in_the_page_and_answered_by_it(
        cx: &mut TestAppContext
    ) {
        let opened = crate::shell::shell_view::test_support::open_shell(cx);
        let window = cx.update(|cx| cx.windows()[0]);
        let driver = Driver::new(window, Arc::new(DrivenClock::default()));
        let view = opened.mock.live_views()[0];
        let answers = [
            ("true", Outcome::Done),
            ("false", Outcome::failed(page_key::NO_TYPING_TARGET)),
        ];
        for (page_reply, expected) in answers {
            let (reply, answer) = std::sync::mpsc::channel();
            let typed = Request::Type { text: "hi".into() };
            cx.update(|cx| driver.execute(typed, &reply, cx));
            assert!(answer.try_recv().is_err(), "waits for the page");
            opened.mock.answer(view, page_reply).unwrap();
            assert_eq!(answer.try_recv().unwrap(), expected, "{page_reply}");
        }
        let replayed = opened
            .mock
            .calls()
            .iter()
            .filter(|call| matches!(call, webview::Call::Ask { script, .. } if script.contains(r#""text":"h""#)))
            .count();
        assert_eq!(replayed, 2);
    }

    fn unmapped_chord() -> Request {
        Request::Keys {
            chord: "alt+shift+f12".into(),
        }
    }

    #[gpui::test]
    fn a_chord_the_window_leaves_unhandled_is_answered_by_the_page_it_was_replayed_in(
        cx: &mut TestAppContext
    ) {
        let opened = crate::shell::shell_view::test_support::open_shell(cx);
        let window = cx.update(|cx| cx.windows()[0]);
        let driver = Driver::new(window, Arc::new(DrivenClock::default()));
        let view = opened.mock.live_views()[0];
        let answers = [
            ("true", Outcome::Done),
            ("false", Outcome::failed(page_key::NO_TYPING_TARGET)),
        ];
        for (page_reply, expected) in answers {
            let (reply, answer) = std::sync::mpsc::channel();
            cx.update(|cx| driver.execute(unmapped_chord(), &reply, cx));
            assert!(answer.try_recv().is_err(), "waits for the page");
            opened.mock.answer(view, page_reply).unwrap();
            assert_eq!(answer.try_recv().unwrap(), expected, "{page_reply}");
        }
    }

    #[gpui::test]
    fn keys_sent_when_no_page_can_receive_them_are_not_acknowledged(cx: &mut TestAppContext) {
        let mut opened = crate::shell::shell_view::test_support::open_shell(cx);
        let window = cx.update(|cx| cx.windows()[0]);
        let driver = Driver::new(window, Arc::new(DrivenClock::default()));
        opened.shell.update(&mut opened.window, |shell, cx| {
            let tab = shell
                .automation_sources(cx)
                .state
                .showing()
                .map(layout::Tab::id);
            let close = layout::Command::CloseTab { tab: tab.unwrap() };
            shell.apply_guarded(vec![close], cx);
        });
        opened.window.run_until_parked();
        for chord in ["enter", "mod+enter", "alt+shift+f12"] {
            let answered = answer_to(cx, &driver, chord);
            assert_eq!(
                answered,
                Outcome::failed(page_key::NO_TYPING_TARGET),
                "{chord}"
            );
        }
    }

    fn answer_to(
        cx: &mut TestAppContext,
        driver: &Driver,
        chord: &str,
    ) -> Outcome {
        let (reply, answer) = std::sync::mpsc::channel();
        let keys = Request::Keys {
            chord: chord.into(),
        };
        cx.update(|cx| driver.execute(keys, &reply, cx));
        answer.try_recv().unwrap()
    }

    #[gpui::test]
    fn a_pane_of_the_shell_is_asked_by_its_identity_and_answers_through_the_reply(
        cx: &mut TestAppContext
    ) {
        let opened = crate::shell::shell_view::test_support::open_shell(cx);
        let window = cx.update(|cx| cx.windows()[0]);
        let driver = Driver::new(window, Arc::new(DrivenClock::default()));
        let pane = opened.pane.to_string();
        let view = opened.mock.live_views()[0];
        let asks = [
            (
                Request::PaneQuery {
                    pane: pane.clone(),
                    label: "Send".into(),
                },
                "[]",
                Outcome::Elements { elements: vec![] },
            ),
            (
                Request::PaneEval {
                    pane,
                    script: "1+1".into(),
                },
                "2",
                Outcome::Value { value: "2".into() },
            ),
        ];
        for (request, page_reply, expected) in asks {
            let (reply, answer) = std::sync::mpsc::channel();
            cx.update(|cx| driver.execute(request.clone(), &reply, cx));
            assert!(answer.try_recv().is_err(), "{request:?} waits for the page");
            opened.mock.answer(view, page_reply).unwrap();
            assert_eq!(answer.try_recv().unwrap(), expected, "{request:?}");
        }
    }

    #[gpui::test]
    fn text_typed_while_a_native_pane_has_focus_is_never_replayed_in_a_page(
        cx: &mut TestAppContext
    ) {
        let mut opened = crate::shell::shell_view::test_support::open_shell(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            let terminal =
                crate::panes::surface::kinds::host::pane_spec::PaneSpec::terminal("t9", "t1", None);
            shell.open_spec(terminal, cx);
        });
        opened.window.run_until_parked();
        let window = cx.update(|cx| cx.windows()[0]);
        let driver = Driver::new(window, Arc::new(DrivenClock::default()));
        let (reply, answer) = std::sync::mpsc::channel();
        let typed = Request::Type { text: "ls".into() };
        cx.update(|cx| driver.execute(typed, &reply, cx));
        assert_eq!(
            answer.try_recv().unwrap(),
            Outcome::failed(page_key::NO_TYPING_TARGET)
        );
        let asked = opened.mock.calls().iter().any(|call| {
            matches!(call, webview::Call::Ask { script, .. } if script.contains(r#""text":"l""#))
        });
        assert!(!asked, "no page was asked");
    }
}

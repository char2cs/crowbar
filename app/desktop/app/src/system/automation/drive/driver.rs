use std::sync::Arc;
use std::sync::mpsc::Sender;
use std::time::Duration;

use gpui::{AnyWindowHandle, App, AsyncApp, Keystroke, Window};

use crate::shell::shell_view::ShellView;
use crate::system::adapters::storage::disk_files::DiskFiles;
use crate::system::automation::drive::dialog_page;
use crate::system::automation::drive::driven_clock::DrivenClock;
use crate::system::automation::drive::outcome::Outcome;
use crate::system::automation::drive::pane;
use crate::system::automation::input::keyboard::input;
use crate::system::automation::input::keyboard::page_key;
use crate::system::automation::input::menu;
use crate::system::automation::input::pointer::click::Click;
use crate::system::automation::input::pointer::mouse;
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

    pub(super) fn execute(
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
            Request::Click(click) => self.click(&click, reply, cx),
            Request::Drag(drag) => finish(reply, mouse::drag(self.window, &drag, cx)),
            Request::ClipboardSet(set) => finish(reply, set.write(&DiskFiles::default(), cx)),
            Request::Menu { path } => finish(reply, menu::activate(&path, cx)),
            Request::Type { text } => self.press(input::typed(&text), reply, cx),
            Request::ClockAdvance { millis } => {
                let by = Duration::from_millis(millis);
                let drawn = self.clock.run_through(by, self.window, cx);
                cx.refresh_windows();
                finish(
                    reply,
                    drawn.map_or_else(Outcome::failed, |()| Outcome::Done),
                );
            },
            Request::Snapshot => dialog_page::report(self.window, reply, cx),
            Request::Quit => {
                cx.quit();
                finish(reply, Outcome::Done);
            },
            Request::Ready => finish(reply, Outcome::Done),
        }
    }

    fn click(
        &self,
        click: &Click,
        reply: &Sender<Outcome>,
        cx: &mut App,
    ) {
        if dialog_page::control_of(&click.target).is_some() {
            return dialog_page::press(self.window, &click.target, reply, cx);
        }
        finish(reply, mouse::click(self.window, click, cx));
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
    use std::cell::{Cell, RefCell};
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
        let click = Request::Click(Click {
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

    const SLIDE: ui::SpringTuning = ui::SpringTuning {
        stiffness: 520.0,
        damping: 50.0,
        mass: 1.0,
    };

    struct Sliding {
        spring: ui::Spring,
        clock: Arc<DrivenClock>,
        drawn: Rc<Cell<f32>>,
        due: Option<std::time::Instant>,
    }

    impl Render for Sliding {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            release_when_due(self);
            self.drawn.set(self.spring.step(self.clock.instant()));
            div().size_full()
        }
    }

    impl Sliding {
        fn after(
            wait: Duration,
            clock: Arc<DrivenClock>,
            drawn: Rc<Cell<f32>>,
        ) -> Self {
            let due = Some(clock.instant() + wait);
            Self {
                spring: ui::Spring::resting(0.0, SLIDE),
                clock,
                drawn,
                due,
            }
        }
    }

    fn release_when_due(slide: &mut Sliding) {
        let now = slide.clock.instant();
        let Some(_) = slide.due.take_if(|due| now >= *due) else {
            return;
        };
        slide.spring.release((1.0, 0.0), now, ui::Motion::default());
    }

    const SLIDES: [(u64, &[u64]); 2] = [(0, &[1_000, 600_000]), (5_000, &[60_000])];

    #[gpui::test]
    fn an_advance_runs_every_frame_a_slide_needs_to_end(cx: &mut TestAppContext) {
        for (wait, advances) in SLIDES {
            let (driver, drawn) = sliding(cx, Duration::from_millis(wait));
            ends_after_each(cx, (&driver, &drawn), advances);
        }
    }

    fn ends_after_each(
        cx: &mut TestAppContext,
        (driver, drawn): (&Driver, &Cell<f32>),
        advances: &[u64],
    ) {
        for millis in advances {
            let advance = Request::ClockAdvance { millis: *millis };
            assert_eq!(answered(cx, driver, advance), Outcome::Done, "{millis}");
            assert_eq!(drawn.get().to_bits(), 1.0_f32.to_bits(), "{millis}");
        }
    }

    fn sliding(
        cx: &mut TestAppContext,
        wait: Duration,
    ) -> (Driver, Rc<Cell<f32>>) {
        let clock = Arc::new(DrivenClock::default());
        let drawn = Rc::new(Cell::new(0.0));
        let (held, seen) = (Arc::clone(&clock), Rc::clone(&drawn));
        let window = cx.add_window(move |_, _| Sliding::after(wait, held, seen));
        (Driver::new(window.into(), clock), drawn)
    }

    fn answered(
        cx: &mut TestAppContext,
        driver: &Driver,
        request: Request,
    ) -> Outcome {
        let (reply, answer) = std::sync::mpsc::channel();
        cx.update(|cx| driver.execute(request, &reply, cx));
        answer.try_recv().unwrap()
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
}

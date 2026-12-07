use std::sync::Arc;
use std::sync::mpsc::Sender;
use std::time::Duration;

use base64::Engine as _;
use base64::engine::general_purpose::STANDARD;
use gpui::{AnyWindowHandle, App, AsyncApp, Keystroke, Window};

use crate::automation::driven_clock::DrivenClock;
use crate::automation::input;
use crate::automation::job::Job;
use crate::automation::outcome::Outcome;
use crate::automation::pane;
use crate::automation::request::Request;
use crate::automation::screenshot;
use crate::shell::shell_view::ShellView;

const ASKED_NOT_SETTLED: &str = "a pane request is answered by its page";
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
            immediate => {
                let outcome = self.settle(immediate, cx);
                finish(reply, outcome);
            },
        }
    }

    fn settle(
        &self,
        request: Request,
        cx: &mut App,
    ) -> Outcome {
        match request {
            Request::Keys { chord } => input::keystroke(&chord).map_or_else(
                || Outcome::failed(format!("{chord:?} is not a key chord")),
                |stroke| self.press(vec![stroke], cx),
            ),
            Request::Type { text } => self.press(input::typed(&text), cx),
            Request::ClockAdvance { millis } => {
                self.clock.advance(Duration::from_millis(millis));
                cx.refresh_windows();
                Outcome::Done
            },
            Request::Screenshot => self.screenshot(cx),
            Request::Quit => {
                cx.quit();
                Outcome::Done
            },
            Request::Ready => Outcome::Done,
            Request::PaneQuery { .. } | Request::PaneEval { .. } => {
                Outcome::failed(ASKED_NOT_SETTLED)
            },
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
        cx: &mut App,
    ) -> Outcome {
        let sent = self
            .window
            .update(cx, |_, window, cx| dispatch_all(strokes, window, cx));
        sent.map_or_else(Outcome::failed, |()| Outcome::Done)
    }

    fn screenshot(
        &self,
        cx: &mut App,
    ) -> Outcome {
        let taken = self
            .window
            .update(cx, |_, window, _| screenshot::capture(window));
        match taken {
            Ok(Ok(png)) => Outcome::Screenshot {
                png_base64: STANDARD.encode(png),
            },
            Ok(Err(error)) => Outcome::failed(error),
            Err(error) => Outcome::failed(error),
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
) {
    for stroke in strokes {
        window.dispatch_keystroke(stroke, cx);
    }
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
    use crate::shell::ports::clock::Clock as _;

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
    fn a_chord_that_is_not_one_is_an_error_outcome(cx: &mut TestAppContext) {
        let rig = rig(cx);
        let bad = Request::Keys {
            chord: "mod+".into(),
        };
        assert!(matches!(run(cx, &rig, bad), Outcome::Failed { .. }));
        assert!(rig.heard.borrow().is_empty(), "nothing pressed");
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
}

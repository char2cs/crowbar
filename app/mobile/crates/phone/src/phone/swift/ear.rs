use gpui::{AnyWindowHandle, AsyncApp, Context, Entity, Window};
use sheet::{Answer, Request};
use ui::Readout;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::heard::touches::{point, touch};
use crate::phone::swift::said::elements::elements;

#[derive(Clone)]
pub struct Ear {
    pub window: AnyWindowHandle,
    pub view: Entity<PhoneView>,
    pub app: AsyncApp,
}

impl std::fmt::Debug for Ear {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Ear")
            .field("view", &self.view)
            .finish_non_exhaustive()
    }
}

impl Ear {
    #[must_use]
    pub fn asked(
        &self,
        question: &str,
    ) -> Option<Request> {
        match understood(question)? {
            Answer::FindElements => self.elements(),
            Answer::FindRow { at } => self.row(at),
            question => self.swipe(&question),
        }
    }

    pub fn told(
        &self,
        message: &str,
    ) {
        if let Some(answer) = understood(message) {
            self.pass_on(&answer);
        }
    }

    fn pass_on(
        &self,
        answer: &Answer,
    ) {
        let heard = self.with_view(|view, window, cx| view.hear(answer, window, cx));
        if heard.is_none() {
            tracing::warn!("the window was gone or busy");
        }
    }

    fn swipe(
        &self,
        question: &Answer,
    ) -> Option<Request> {
        let touch = touch(question)?;
        let begins = self.with_view(|view, window, cx| view.takes(touch, window, cx));
        let begins = begins.unwrap_or_default();
        Some(Request::Swipe { begins })
    }

    fn row(
        &self,
        at: sheet::Point,
    ) -> Option<Request> {
        let row = self.with_view(|view, window, cx| view.row_at(point(at), window, cx))?;
        Some(Request::Row { row })
    }

    fn elements(&self) -> Option<Request> {
        let read = self.window.update(&mut self.app.clone(), |_, window, cx| {
            let rest = self.view.read(cx).rest();
            let parts = Readout::of(window, cx);
            self.view.update(cx, |view, _| view.rest_as_before(rest));
            elements(rest.times(), parts)
        });
        read.ok()
    }

    fn with_view<Found>(
        &self,
        ask: impl FnOnce(&mut PhoneView, &mut Window, &mut Context<'_, PhoneView>) -> Found,
    ) -> Option<Found> {
        let answer = self.window.update(&mut self.app.clone(), |_, window, cx| {
            self.view.update(cx, |view, cx| ask(view, window, cx))
        });
        answer.ok()
    }
}

fn understood(said: &str) -> Option<Answer> {
    let answer = Answer::from_json(said);
    let answer =
        answer.inspect_err(|error| tracing::error!(%error, "Swift said something unknown"));
    answer.ok()
}

#[cfg(target_os = "ios")]
impl platform::Listener for Ear {
    fn answer(
        &self,
        question: &str,
    ) -> Option<String> {
        self.asked(question)?.to_json().ok()
    }

    fn hear(
        &self,
        message: &str,
    ) {
        self.told(message);
    }
}

#[cfg(test)]
mod tests {
    use std::io;
    use std::sync::mpsc::{Sender, channel};

    use gpui::{TestAppContext, px};
    use sheet::ElementRole;
    use sidebar::DemoShell;
    use tracing::Dispatch;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, begin, open};

    const PHONE: gpui::Pixels = px(402.0);
    const PAD: gpui::Pixels = px(834.0);

    fn swipe(
        x: f32,
        across: f32,
    ) -> String {
        format!(
            r#"{{"kind":"findSwipe","at":{{"x":{x},"y":400}},"movement":{{"x":{across},"y":0}},"across":{{"before":0,"after":0}},"along":{{"before":0,"after":0}}}}"#
        )
    }

    fn begins(
        opened: &Opened,
        x: f32,
        across: f32,
    ) -> bool {
        opened.ear.asked(&swipe(x, across)) == Some(Request::Swipe { begins: true })
    }

    #[gpui::test]
    fn a_swipe_begins_only_where_it_leads_somewhere(cx: &mut TestAppContext) {
        let mut with_a_thread = Route::default();
        with_a_thread.enter_host("local");
        with_a_thread.open_thread(("inv", "chat"));
        for (route, width, (x, across), want) in [
            (Route::default(), PHONE, (10.0, 12.0), true),
            (Route::default(), PHONE, (200.0, -12.0), true),
            (Route::default(), PAD, (600.0, -12.0), false),
            (with_a_thread.clone(), PAD, (600.0, -12.0), true),
            (with_a_thread.clone(), PHONE, (200.0, -12.0), true),
            (with_a_thread, PHONE, (200.0, 12.0), true),
        ] {
            let opened = open(cx, (route.clone(), width));
            assert_eq!(begins(&opened, x, across), want, "{route:?} {x} {across}");
        }
    }

    #[gpui::test]
    fn the_parts_on_the_screen_are_listed_and_asking_is_no_change(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = begin(cx, (route, PHONE), DemoShell::rich());
        opened.load();
        opened.frame();
        let first = opened.ear.asked(r#"{"kind":"findElements"}"#);
        opened.frame();
        assert_eq!(opened.ear.asked(r#"{"kind":"findElements"}"#), first);
        let Some(Request::Elements {
            times_at_rest,
            items,
        }) = first
        else {
            panic!("elements");
        };
        assert_eq!(times_at_rest, 1);
        let back = items.iter().find(|item| item.id == "back-thread");
        let back = back.map(|item| (item.label.as_str(), item.role, item.frame.width));
        assert_eq!(back, Some(("Back", ElementRole::Button, 44.0)));
    }

    #[gpui::test]
    fn what_nobody_knows_is_not_answered(cx: &mut TestAppContext) {
        let opened = open(cx, (Route::default(), PHONE));
        for question in ["", "{}", r#"{"kind":"fly"}"#, r#"{"kind":"newThread"}"#] {
            assert_eq!(opened.ear.asked(question), None, "{question}");
        }
        let row = opened.ear.asked(r#"{"kind":"findRow","at":{"x":1,"y":1}}"#);
        assert_eq!(row, Some(Request::Row { row: None }));
    }

    struct Lines(Sender<String>);

    impl io::Write for Lines {
        fn write(
            &mut self,
            line: &[u8],
        ) -> io::Result<usize> {
            let said = String::from_utf8_lossy(line).into_owned();
            self.0.send(said).map_err(io::Error::other)?;
            Ok(line.len())
        }

        fn flush(&mut self) -> io::Result<()> {
            Ok(())
        }
    }

    #[gpui::test]
    fn a_kind_that_nobody_knows_is_logged(cx: &mut TestAppContext) {
        const UNKNOWN: &str = r#"{"kind":"findUnicorn"}"#;
        const CASES: [fn(&Ear); 2] = [
            |ear| assert_eq!(ear.asked(UNKNOWN), None),
            |ear| ear.told(UNKNOWN),
        ];
        let opened = open(cx, (Route::default(), PHONE));
        for say in CASES {
            let (sender, lines) = channel();
            let log = tracing_subscriber::fmt().with_writer(move || Lines(sender.clone()));
            let log = Dispatch::new(log.finish());
            let so_no_thread_decides_alone = Dispatch::new(tracing_subscriber::fmt().finish());
            tracing::dispatcher::with_default(&log, || say(&opened.ear));
            drop((log, so_no_thread_decides_alone));
            let lines: String = lines.iter().collect();
            assert!(lines.contains("findUnicorn"), "{lines}");
        }
    }
}

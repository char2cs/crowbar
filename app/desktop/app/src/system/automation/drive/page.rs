#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::super::driver::Driver;
    use crate::system::automation::drive::driven_clock::DrivenClock;
    use crate::system::automation::drive::outcome::Outcome;
    use crate::system::automation::input::keyboard::page_key;
    use crate::system::automation::report::wire::request::Request;
    use std::sync::Arc;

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

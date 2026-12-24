use std::sync::Arc;
use std::sync::mpsc::Sender;

use serde_json::Value;
use webview::Handle;

use crate::system::automation::drive::outcome::Outcome;
use crate::system::automation::input::keyboard::page_answer::PageAnswer;

const UNANSWERED: &str = "the pane's page did not answer";

pub(super) fn query(
    pane: &Handle,
    label: &str,
    reply: Sender<Outcome>,
) -> webview::Result<()> {
    let pending = awaiting(reply);
    let heard = Arc::clone(&pending);
    let asked = pane.query(label, move |text| heard.give(elements_in(&text)));
    told(&pending, asked)
}

pub(super) fn eval(
    pane: &Handle,
    script: &str,
    reply: Sender<Outcome>,
) -> webview::Result<()> {
    let pending = awaiting(reply);
    let heard = Arc::clone(&pending);
    let asked = pane.ask(script, move |text| heard.give(value_in(text)));
    told(&pending, asked)
}

fn awaiting(reply: Sender<Outcome>) -> Arc<PageAnswer> {
    Arc::new(PageAnswer::new(reply, Outcome::failed(UNANSWERED)))
}

fn told(
    pending: &PageAnswer,
    asked: webview::Result<()>,
) -> webview::Result<()> {
    asked.inspect_err(|error| pending.give(Outcome::failed(error)))
}

fn value_in(value: String) -> Outcome {
    Outcome::Value { value }
}

fn elements_in(reply: &str) -> Outcome {
    serde_json::from_str::<Vec<Value>>(reply)
        .map_or_else(Outcome::failed, |elements| Outcome::Elements { elements })
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::sync::mpsc;

    use webview::{
        Bounds, Config, Handle, Host, Kind, MockPlatform, ParentWindow, ViewLifecycle as _,
        Visibility,
    };

    use super::*;

    const UNIT: Bounds = Bounds {
        x: 0.0,
        y: 0.0,
        width: 1.0,
        height: 1.0,
    };

    fn pane() -> (Rc<MockPlatform>, Handle) {
        let mock = Rc::new(MockPlatform::default());
        let host = Host::with_platform(Rc::<MockPlatform>::clone(&mock));
        let handle = host.create_in(ParentWindow::X11(1), config()).unwrap();
        (mock, handle)
    }

    fn config() -> Config {
        Config {
            url: "x".into(),
            bounds: UNIT,
            kind: Kind::Core,
            visibility: Visibility::Shown,
            background: None,
            initialization_script: None,
            on_ipc: Arc::new(|_| {}),
            on_page: None,
        }
    }

    fn answered(reply: &str) -> Outcome {
        let (mock, handle) = pane();
        let (sink, answers) = mpsc::channel();
        query(&handle, "Send", sink).unwrap();
        mock.answer(handle.id(), reply).unwrap();
        answers.try_recv().unwrap()
    }

    #[test]
    fn a_query_answers_with_the_elements_the_page_found() {
        let found = r#"[{"role":"button","name":"Send","text":"Go","disabled":false}]"#;
        let cases = [(found, 1), ("[]", 0)];
        for (reply, count) in cases {
            let found = match answered(reply) {
                Outcome::Elements { elements } => Some(elements.len()),
                _ => None,
            };
            assert_eq!(found, Some(count), "{reply}");
        }
    }

    #[test]
    fn a_reply_that_is_not_a_list_is_an_error() {
        assert!(matches!(answered("undefined"), Outcome::Failed { .. }));
    }

    #[test]
    fn a_question_the_page_drops_is_answered_as_unanswered_not_left_hanging_up() {
        let (_mock, handle) = pane();
        let (first, answers) = mpsc::channel();
        query(&handle, "Send", first).unwrap();
        let (second, _later) = mpsc::channel();
        eval(&handle, "1", second).unwrap();
        assert_eq!(
            answers.try_recv(),
            Ok(Outcome::failed("the pane's page did not answer"))
        );
    }

    #[test]
    fn a_view_that_cannot_be_asked_is_answered_with_its_own_reason() {
        let (mock, handle) = pane();
        mock.destroy(handle.id()).unwrap();
        let (sink, answers) = mpsc::channel();
        let refused = query(&handle, "Send", sink).unwrap_err();
        assert_eq!(answers.try_recv(), Ok(Outcome::failed(refused)));
    }

    #[test]
    fn an_eval_returns_what_the_script_returned() {
        let (mock, handle) = pane();
        let (sink, answers) = mpsc::channel();
        eval(&handle, "1+1", sink).unwrap();
        mock.answer(handle.id(), "2").unwrap();
        assert_eq!(answers.try_recv(), Ok(Outcome::Value { value: "2".into() }));
    }
}

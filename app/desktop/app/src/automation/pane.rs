use serde_json::Value;
use webview::Handle;

pub(crate) fn query(
    pane: &Handle,
    label: &str,
    reply: impl Fn(Result<Vec<Value>, serde_json::Error>) + Send + 'static,
) -> webview::Result<()> {
    pane.query(label, move |text| reply(elements_in(&text)))
}

pub(crate) fn eval(
    pane: &Handle,
    script: &str,
    reply: impl Fn(String) + Send + 'static,
) -> webview::Result<()> {
    pane.ask(script, reply)
}

fn elements_in(reply: &str) -> Result<Vec<Value>, serde_json::Error> {
    serde_json::from_str(reply)
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::sync::Arc;
    use std::sync::mpsc;

    use webview::{Bounds, Config, Handle, Host, Kind, MockPlatform, ParentWindow, Visibility};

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

    fn answered(reply: &str) -> Result<Vec<Value>, serde_json::Error> {
        let (mock, handle) = pane();
        let (sink, answers) = mpsc::channel();
        query(&handle, "Send", move |found| {
            sink.send(found).unwrap_or_default();
        })
        .unwrap();
        mock.answer(handle.id(), reply).unwrap();
        answers.try_recv().unwrap()
    }

    #[test]
    fn a_query_answers_with_the_elements_the_page_found() {
        let found = r#"[{"role":"button","name":"Send","text":"Go","disabled":false}]"#;
        let cases = [(found, 1), ("[]", 0)];
        for (reply, count) in cases {
            assert_eq!(answered(reply).unwrap().len(), count, "{reply}");
        }
    }

    #[test]
    fn a_reply_that_is_not_a_list_is_an_error() {
        assert!(answered("undefined").is_err());
    }

    #[test]
    fn an_eval_returns_what_the_script_returned() {
        let (mock, handle) = pane();
        let (sink, answers) = mpsc::channel();
        eval(&handle, "1+1", move |text| {
            sink.send(text).unwrap_or_default();
        })
        .unwrap();
        mock.answer(handle.id(), "2").unwrap();
        assert_eq!(answers.try_recv().as_deref(), Ok("2"));
    }
}

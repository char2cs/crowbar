use crate::error::Result;
use crate::hosted_page::host::handle::{Handle, RECEIVER};
use crate::hosted_page::view::Snapshot;

const QUERY: &str = include_str!("query.js");

impl Handle {
    pub fn eval(
        &self,
        script: &str,
    ) -> Result<()> {
        self.platform.eval(self.id, script)
    }

    pub fn ask(
        &self,
        script: &str,
        reply: impl Fn(String) + Send + 'static,
    ) -> Result<()> {
        self.platform.ask(self.id, script, Box::new(reply))
    }

    pub fn query(
        &self,
        label: &str,
        reply: impl Fn(String) + Send + 'static,
    ) -> Result<()> {
        self.ask(&query_script(label), reply)
    }

    pub fn navigate(
        &self,
        url: &str,
    ) -> Result<()> {
        self.platform.navigate(self.id, url)
    }

    pub fn readdress(
        &self,
        url: &str,
    ) -> Result<()> {
        self.platform.readdress(self.id, url)
    }

    pub fn zoom(
        &self,
        factor: f64,
    ) -> Result<()> {
        self.platform.zoom(self.id, factor)
    }

    pub fn capture(
        &self,
        done: impl FnOnce(Option<Snapshot>) + Send + 'static,
    ) -> Result<()> {
        self.platform.capture(self.id, Box::new(done))
    }

    pub fn reveal(
        &self,
        done: impl FnOnce() + Send + 'static,
    ) -> Result<()> {
        self.platform.reveal(self.id, Box::new(done))
    }

    pub fn post_message(
        &self,
        text: &str,
    ) -> Result<()> {
        self.eval(&receive_script(text))
    }
}

fn receive_script(text: &str) -> String {
    let literal = serde_json::to_string(text).unwrap_or_else(|_| String::from("\"\""));
    format!("window.{RECEIVER}&&window.{RECEIVER}({literal})")
}

fn query_script(label: &str) -> String {
    let literal = serde_json::to_string(label).unwrap_or_else(|_| String::from("\"\""));
    format!("({QUERY})({literal})")
}

#[cfg(test)]
mod tests {
    use crate::backend::Call;
    use crate::test_support::view_fixtures::handle;

    const CASES: &[(&str, &str, &str)] = &[
        (
            "quotes, newlines and a closing script tag",
            "a\"b\n</script>",
            r#"window.__crowbarReceive&&window.__crowbarReceive("a\"b\n</script>")"#,
        ),
        (
            "plain text",
            "hi",
            r#"window.__crowbarReceive&&window.__crowbarReceive("hi")"#,
        ),
    ];

    #[test]
    fn what_a_view_is_asked_comes_back_to_the_asker() {
        let (mock, view) = handle();
        let (sink, answers) = std::sync::mpsc::channel();
        view.ask("1+1", move |text| sink.send(text).unwrap_or_default())
            .unwrap();
        mock.answer(view.id(), "2").unwrap();
        assert_eq!(answers.try_recv().as_deref(), Ok("2"));
    }

    #[test]
    fn a_page_is_told_its_next_address_and_stays_where_it_is() {
        let (mock, view) = handle();
        let before = mock.calls().len();
        view.readdress("crowbar://local/?g=2").unwrap();
        let told = Call::Readdress {
            id: view.id(),
            url: "crowbar://local/?g=2".into(),
        };
        assert_eq!(mock.calls()[before..], [told]);
    }

    #[test]
    fn a_query_is_answered_with_what_the_page_found() {
        let (mock, view) = handle();
        let (sink, answers) = std::sync::mpsc::channel();
        view.query("Send", move |text| sink.send(text).unwrap_or_default())
            .unwrap();
        mock.answer(view.id(), "[]").unwrap();
        assert_eq!(answers.try_recv().as_deref(), Ok("[]"));
    }

    #[test]
    fn a_query_leaves_the_list_for_the_platform_to_write_out_once() {
        let (mock, view) = handle();
        view.query("Send", |_| {}).unwrap();
        let asked = mock.calls().into_iter().find_map(|call| match call {
            Call::Ask { script, .. } => Some(script),
            _ => None,
        });
        let asked = asked.expect("the page is asked");
        assert!(!asked.contains("JSON.stringify"), "{asked}");
    }

    #[test]
    fn post_message_escapes_the_text_into_a_script_literal() {
        for (name, text, expected) in CASES {
            let (mock, view) = handle();
            view.post_message(text).unwrap();
            let script = mock.calls().into_iter().find_map(|call| match call {
                Call::Eval { script, .. } => Some(script),
                _ => None,
            });
            assert_eq!(script.as_deref(), Some(*expected), "{name}");
        }
    }
}

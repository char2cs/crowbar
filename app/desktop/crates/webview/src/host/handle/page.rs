use crate::error::Result;
use crate::host::handle::{Handle, RECEIVER};
use crate::view::Snapshot;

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
    format!(
        "(()=>{{const label={literal};return JSON.stringify([...document.querySelectorAll('[aria-label]')].filter(e=>e.getAttribute('aria-label')===label).map(e=>({{role:e.getAttribute('role')||e.tagName.toLowerCase(),name:label,text:(e.textContent||'').trim(),disabled:e.matches(':disabled')||e.getAttribute('aria-disabled')==='true'}})))}})()"
    )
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
    fn a_query_asks_the_page_for_the_elements_with_the_label() {
        let (mock, view) = handle();
        view.query("Send \"now\"", |_| {}).unwrap();
        let script = mock.calls().into_iter().find_map(|call| match call {
            Call::Ask { script, .. } => Some(script),
            _ => None,
        });
        let script = script.unwrap();
        assert!(
            script.contains(r#"const label="Send \"now\"";"#),
            "{script}"
        );
        assert!(
            script.contains("getAttribute('aria-label')===label"),
            "{script}"
        );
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

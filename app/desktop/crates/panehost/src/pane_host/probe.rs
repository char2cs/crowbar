use layout::{Reach, ScrollFacts};
use protocol::PaneId;
use serde_json::Value;

use crate::error::Result;
use crate::pane_host::PaneHost;

const SCRIPT: &str = include_str!("../../../../../panes/src/lib/scroll-probe.js");

impl PaneHost {
    pub fn probe(
        &self,
        pane: &PaneId,
        (x, y): (f32, f32),
        reply: impl Fn(ScrollFacts) + Send + 'static,
    ) -> Result<()> {
        let slot = self.slot_of(pane)?;
        if slot.kind == webview::Kind::Browser {
            reply(ScrollFacts::KEEPS);
            return Ok(());
        }
        let script = format!("({SCRIPT})({x},{y})");
        Ok(slot.handle.ask(&script, move |text| {
            reply(facts_in(&text).unwrap_or(ScrollFacts::KEEPS));
        })?)
    }
}

fn facts_in(reply: &str) -> Option<ScrollFacts> {
    let found: Value = serde_json::from_str(reply).ok()?;
    Some(ScrollFacts {
        handle: found.get("handle")?.as_bool()?,
        x: reach_in(found.get("x")?)?,
        y: reach_in(found.get("y")?)?,
    })
}

fn reach_in(axis: &Value) -> Option<Reach> {
    if axis.is_null() {
        return Some(Reach::Fixed);
    }
    Some(Reach::Scrolls {
        back: axis.get("back")?.as_bool()?,
        ahead: axis.get("ahead")?.as_bool()?,
    })
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc::{self, Receiver, TryRecvError};

    use layout::{Reach, ScrollFacts};
    use webview::Call;

    use super::*;
    use crate::catalog::PaneLifecycle;
    use crate::error::Error;
    use crate::test_support::{Fixture, browser_at, fixture, instance, pane_type};

    fn pane(id: &str) -> PaneId {
        PaneId::new(id).unwrap()
    }

    fn asked(f: &Fixture) -> Vec<(webview::Id, String)> {
        let calls = f.mock.calls().into_iter();
        calls
            .filter_map(|call| match call {
                Call::Ask { id, script } => Some((id, script)),
                _ => None,
            })
            .collect()
    }

    fn probe(
        f: &Fixture,
        id: &str,
    ) -> (Result<()>, Receiver<ScrollFacts>) {
        let (sink, facts) = mpsc::channel();
        let sent = f.host.probe(&pane(id), (12.5, 40.0), move |found| {
            sink.send(found).unwrap_or_default();
        });
        (sent, facts)
    }

    fn shown_chat() -> Fixture {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        f
    }

    fn probing_a_pane_asks_its_view_and_reads_the_reply() {
        let f = shown_chat();
        let (sent, facts) = probe(&f, "p1");
        assert!(sent.is_ok(), "{sent:?}");
        assert_eq!(facts.try_recv(), Err(TryRecvError::Empty), "no reply yet");
        let questions = asked(&f);
        assert_eq!(questions.len(), 1, "one question per probe");
        let (view, script) = &questions[0];
        assert!(script.contains("function scrollProbe"), "{script}");
        assert!(script.ends_with(")(12.5,40)"), "{script}");
        f.mock
            .answer(
                *view,
                r#"{"handle":true,"x":null,"y":{"back":false,"ahead":true}}"#,
            )
            .unwrap();
        let down = Reach::Scrolls {
            back: false,
            ahead: true,
        };
        let expected = ScrollFacts {
            handle: true,
            x: Reach::Fixed,
            y: down,
        };
        assert_eq!(facts.try_recv(), Ok(expected));
    }

    fn a_pane_without_a_view_has_no_facts() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &[], None);
        for id in ["p1", "nope"] {
            let (sent, facts) = probe(&f, id);
            assert!(matches!(sent, Err(Error::NotShown(_))), "{id}: {sent:?}");
            assert_eq!(facts.try_recv(), Err(TryRecvError::Disconnected), "{id}");
        }
        assert!(asked(&f).is_empty(), "nothing asked");
    }

    fn a_garbled_reply_keeps_the_swipe_with_the_page() {
        let garbled = [
            "",
            "null",
            "{}",
            "not json",
            r#""{\"handle\":true,\"x\":null,\"y\":null}""#,
            r#"{"handle":1,"x":null,"y":null}"#,
            r#"{"handle":true,"x":null}"#,
            r#"{"handle":true,"x":{"back":true},"y":null}"#,
            r#"{"handle":true,"x":null,"y":[true,true]}"#,
        ];
        let f = shown_chat();
        for reply in garbled {
            let (_, facts) = probe(&f, "p1");
            let (view, _) = asked(&f).pop().unwrap();
            f.mock.answer(view, reply).unwrap();
            assert_eq!(facts.try_recv(), Ok(ScrollFacts::KEEPS), "{reply}");
        }
    }

    fn a_browser_page_keeps_every_swipe_without_being_asked() {
        let mut f = fixture();
        f.host
            .registry_mut()
            .register(pane_type("core.browser", PaneLifecycle::KeepAlive))
            .unwrap();
        let page = browser_at("b1", "https://example.com/");
        f.sync(&[page], &["b1"], Some("b1"));
        let (sent, facts) = probe(&f, "b1");
        assert!(sent.is_ok(), "{sent:?}");
        assert_eq!(facts.try_recv(), Ok(ScrollFacts::KEEPS), "answered at once");
        assert!(
            asked(&f).is_empty(),
            "the site's script world is left alone"
        );
    }

    const CASES: &[fn()] = &[
        probing_a_pane_asks_its_view_and_reads_the_reply,
        a_pane_without_a_view_has_no_facts,
        a_garbled_reply_keeps_the_swipe_with_the_page,
        a_browser_page_keeps_every_swipe_without_being_asked,
    ];

    #[test]
    fn a_probe_reports_what_the_pane_s_page_says() {
        for case in CASES {
            case();
        }
    }
}

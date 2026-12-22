use crate::model::live::held::Entities;
use crate::model::live::intents::intent::Intent;

#[derive(Debug)]
pub(super) struct HeldIntent {
    pub(super) ticket: u64,
    pub(super) host: String,
    pub(super) intent: Intent,
    heard_when_sent: u64,
    answered: bool,
}

impl HeldIntent {
    pub(super) fn sent(
        ticket: u64,
        (host, intent): (&str, Intent),
        store: &Entities,
    ) -> Self {
        Self {
            ticket,
            host: host.to_owned(),
            heard_when_sent: store.heard(intent.record()),
            intent,
            answered: false,
        }
    }

    pub(super) fn answer(&mut self) {
        self.answered = true;
    }

    pub(super) fn is_over(
        &self,
        (host, store): (&str, &Entities),
    ) -> bool {
        if self.host != host || !self.answered {
            return false;
        }
        let heard = store.heard(self.intent.record()) != self.heard_when_sent;
        heard || self.intent.is_recorded(store)
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use super::*;
    use crate::test_support::store_of;

    const HOST: &str = "local";

    fn thread(title: &str) -> Frame {
        Frame::decode(&format!(
            r#"{{"t":"entity","scope":"space:p","kind":"thread","id":"t","v":2,"data":{{"thread":"t","title":"{title}"}}}}"#
        ))
        .unwrap()
    }

    type Step = (&'static str, bool, Option<&'static str>, bool);

    const CASES: [Step; 6] = [
        (HOST, false, None, false),
        (HOST, false, Some("Else"), false),
        (HOST, true, None, false),
        (HOST, true, Some("Else"), true),
        (HOST, true, Some("New"), true),
        ("elsewhere", true, Some("New"), false),
    ];

    #[test]
    fn an_intent_is_over_once_answered_and_its_record_was_heard_or_shows_it() {
        for (host, answered, heard, over) in CASES {
            let mut store = store_of(&[("thread", "t", r#"{"thread":"t","title":"Old"}"#)]);
            let intent = Intent::ThreadNamed {
                thread: "t".into(),
                name: "New".into(),
            };
            let mut held = HeldIntent::sent(1, (HOST, intent), &store);
            if let Some(title) = heard {
                store.apply(thread(title));
            }
            if answered {
                held.answer();
            }
            let is_over = held.is_over((host, &store));
            assert_eq!(is_over, over, "{host} {answered} {heard:?}");
        }
    }
}

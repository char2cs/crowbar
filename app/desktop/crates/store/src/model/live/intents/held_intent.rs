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

    pub(super) fn waits_for(
        &self,
        earlier: &Self,
    ) -> bool {
        earlier.intent.action().is_none() && self.follows(earlier)
    }

    pub(super) fn leave_its_frame_to(
        &self,
        later: &mut Self,
        store: &Entities,
    ) {
        if !later.follows(self) {
            return;
        }
        let heard = store.heard(self.intent.record());
        let taken = heard.min(self.heard_when_sent + 1);
        later.heard_when_sent = later.heard_when_sent.max(taken);
    }

    fn follows(
        &self,
        earlier: &Self,
    ) -> bool {
        let same_record =
            self.host == earlier.host && self.intent.record() == earlier.intent.record();
        self.ticket > earlier.ticket && same_record
    }

    pub(super) fn refused_stays(
        &mut self,
        reason: &str,
    ) -> bool {
        self.intent.refused_stays(reason)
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
        let heard = store.heard(self.intent.record()) > self.heard_when_sent;
        heard && !self.intent.waits(store) || self.intent.is_recorded(store)
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use super::*;
    use crate::model::live::intents::placing::Placing;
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

    fn over_after((host, answered, heard, _): Step) -> bool {
        let mut store = store_of(&[("thread", "t", r#"{"thread":"t","title":"Old"}"#)]);
        let intent = Intent::ThreadNamed {
            thread: "t".into(),
            name: "New".into(),
        };
        let mut held = HeldIntent::sent(1, (HOST, intent), &store);
        let errors = heard.map(|title| store.apply(thread(title)));
        assert_eq!(errors.map_or(0, |errors| errors.len()), 0);
        answered.then(|| held.answer());
        held.is_over((host, &store))
    }

    fn moving(data: &str) -> Frame {
        Frame::decode(&format!(
            r#"{{"t":"entity","scope":"space:p","kind":"thread","id":"t","v":2,"data":{{"thread":"t",{data}}}}}"#
        ))
        .unwrap()
    }

    fn placed_in_f() -> Intent {
        let placing = Placing {
            row: "t".into(),
            under: "f".into(),
            parent: "f".into(),
            index: 0,
        };
        Intent::ThreadPlaced {
            thread: "t".into(),
            placing,
        }
    }

    #[test]
    fn a_placed_thread_stays_where_it_was_put_while_its_move_waits() {
        const CASES: [(&str, bool); 4] = [
            (r#""movingTo":"f""#, false),
            (r#""movingTo":"""#, false),
            (r#""pendingMove":"wt""#, false),
            (r#""title":"Else""#, true),
        ];
        for (data, over) in CASES {
            let mut store = store_of(&[("thread", "t", r#"{"thread":"t"}"#)]);
            let mut held = HeldIntent::sent(1, (HOST, placed_in_f()), &store);
            held.answer();
            assert_eq!(store.apply(moving(data)).len(), 0);
            assert_eq!(held.is_over((HOST, &store)), over, "{data}");
        }
    }

    #[test]
    fn an_intent_is_over_once_answered_and_its_record_was_heard_or_shows_it() {
        for step in CASES {
            assert_eq!(over_after(step), step.3, "{step:?}");
        }
    }
}

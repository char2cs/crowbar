use daemonapi::Frame;
use serde_json::json;
use tokio::sync::mpsc;

const KIND: &str = "space";
const RESYNC: &str = "resync";
const SUBSCRIBE: &str = "sub";
const UNSUBSCRIBE: &str = "unsub";

pub fn scope_of(space: &str) -> String {
    format!("{KIND}:{space}")
}

fn send(
    outgoing: &mpsc::UnboundedSender<String>,
    (op, scope): (&str, &str),
) {
    let request = json!({"op": op, "scope": scope}).to_string();
    if outgoing.send(request).is_err() {
        tracing::debug!(scope, "the stream closed before the request went out");
    }
}

#[derive(Debug, Default)]
pub struct SpaceScope {
    held: Option<String>,
}

impl SpaceScope {
    pub fn sync(
        &mut self,
        selected: Option<&str>,
        outgoing: &mpsc::UnboundedSender<String>,
    ) {
        let wanted = selected.map(scope_of);
        if wanted == self.held {
            return;
        }
        if let Some(released) = &self.held {
            send(outgoing, (UNSUBSCRIBE, released));
        }
        if let Some(taken) = &wanted {
            send(outgoing, (SUBSCRIBE, taken));
        }
        self.held = wanted;
    }

    pub fn hear(
        &self,
        frame: &Frame,
        outgoing: &mpsc::UnboundedSender<String>,
    ) -> bool {
        let Frame::Closed { scope, reason, .. } = frame else {
            return false;
        };
        if self.held.as_deref() != Some(scope.as_str()) || reason != RESYNC {
            return false;
        }
        send(outgoing, (SUBSCRIBE, scope));
        true
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use super::*;

    struct Case {
        name: &'static str,
        selections: &'static [Option<&'static str>],
        live: &'static [&'static str],
        wire: usize,
    }

    const CASES: &[Case] = &[
        Case {
            name: "nothing selected holds nothing",
            selections: &[None],
            live: &[],
            wire: 0,
        },
        Case {
            name: "a selection subscribes once however often it is repeated",
            selections: &[Some("s1"), Some("s1"), Some("s1")],
            live: &["space:s1"],
            wire: 1,
        },
        Case {
            name: "a switch drops the old scope before taking the new",
            selections: &[Some("s1"), Some("s2"), Some("s3")],
            live: &["space:s3"],
            wire: 5,
        },
        Case {
            name: "deselecting drops the scope",
            selections: &[Some("s1"), None, None],
            live: &[],
            wire: 2,
        },
    ];

    struct Replayed {
        live: BTreeSet<String>,
        most: usize,
        count: usize,
    }

    fn replay(sent: &mut mpsc::UnboundedReceiver<String>) -> Replayed {
        let mut replayed = Replayed {
            live: BTreeSet::new(),
            most: 0,
            count: 0,
        };
        while let Ok(text) = sent.try_recv() {
            let request: serde_json::Value = serde_json::from_str(&text).unwrap();
            let scope = request["scope"].as_str().unwrap().to_owned();
            match request["op"].as_str() {
                Some("sub") => replayed.live.insert(scope),
                _ => replayed.live.remove(&scope),
            };
            replayed.most = replayed.most.max(replayed.live.len());
            replayed.count += 1;
        }
        replayed
    }

    fn select_all(
        scope: &mut SpaceScope,
        selections: &[Option<&str>],
        outgoing: &mpsc::UnboundedSender<String>,
    ) {
        for selection in selections {
            scope.sync(*selection, outgoing);
        }
    }

    #[test]
    fn a_host_holds_exactly_one_space_scope_and_a_switch_drops_the_old_one() {
        for case in CASES {
            let (outgoing, mut sent) = mpsc::unbounded_channel();
            let mut scope = SpaceScope::default();
            select_all(&mut scope, case.selections, &outgoing);
            let replayed = replay(&mut sent);
            let live: Vec<&str> = replayed.live.iter().map(String::as_str).collect();
            assert_eq!(live, case.live, "{}", case.name);
            assert!(replayed.most <= 1, "{}", case.name);
            assert_eq!(replayed.count, case.wire, "{}", case.name);
        }
    }

    #[test]
    fn a_resync_of_the_held_scope_subscribes_again_and_nothing_else_does() {
        let (outgoing, mut sent) = mpsc::unbounded_channel();
        let mut scope = SpaceScope::default();
        scope.sync(Some("s1"), &outgoing);
        let decode = |text: &str| Frame::decode(text).unwrap();
        let frames = [
            decode(r#"{"t":"closed","scope":"space:s1","reason":"resync"}"#),
            decode(r#"{"t":"closed","scope":"space:s2","reason":"resync"}"#),
            decode(r#"{"t":"closed","scope":"space:s1","reason":"gone"}"#),
            decode(r#"{"t":"signal","scope":"space:s1","kind":"slot.changed"}"#),
        ];
        let heard: Vec<bool> = frames
            .iter()
            .map(|frame| scope.hear(frame, &outgoing))
            .collect();
        assert_eq!(heard, [true, false, false, false]);
        let replayed = replay(&mut sent);
        assert_eq!((replayed.live.len(), replayed.count), (1, 2));
    }
}

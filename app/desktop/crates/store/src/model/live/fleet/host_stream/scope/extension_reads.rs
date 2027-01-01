use std::sync::Arc;

use serde_json::Value;

use crate::extensions::{Change, HostExtensions};
use crate::model::live::fleet::host_stream::scope::scope_wire::space_of;
use crate::model::live::state::Hub;
use crate::model::live::{Outcome, OutcomeSink};

pub(crate) const EVENT: &str = "extension.event";

pub(crate) fn event(
    (host, scope, extension): (&str, &str, &str),
    data: Option<Value>,
) -> Option<Outcome> {
    let read = space_of(scope).zip(data).and_then(|(space, data)| {
        let name = data.get("name")?.as_str()?.to_owned();
        let payload = data.get("payload").cloned().unwrap_or_default();
        Some((space.to_owned(), name, payload))
    });
    let Some((space, name, payload)) = read.filter(|_| !extension.is_empty()) else {
        tracing::warn!(scope, extension, "an extension event did not decode");
        return None;
    };
    Some(Outcome::ExtensionEvent {
        host: host.to_owned(),
        extension: extension.to_owned(),
        space,
        name,
        payload,
    })
}

pub(crate) fn read(
    hub: &Hub,
    host: &str,
) {
    if let Some(extensions) = of(hub, host) {
        tokio::spawn(connect(extensions));
    }
}

pub(crate) fn read_again(
    hub: &Hub,
    host: &str,
    outcome: &OutcomeSink,
) {
    let Some(extensions) = of(hub, host) else {
        return;
    };
    let (outcome, back) = (Arc::clone(outcome), Outcome::HostBack(host.to_owned()));
    tokio::spawn(async move {
        connect(extensions).await;
        outcome(back);
    });
}

pub(crate) fn hear(
    hub: &Hub,
    (host, change): (&str, Change),
) {
    if let Some(extensions) = of(hub, host) {
        tokio::spawn(apply(extensions, change));
    }
}

fn of(
    hub: &Hub,
    host: &str,
) -> Option<Arc<HostExtensions>> {
    hub.read(|state| {
        let slot = state.hosts.iter().find(|slot| slot.spec.id == host)?;
        Some(Arc::clone(&slot.extensions))
    })
}

async fn connect(extensions: Arc<HostExtensions>) {
    extensions.connect().await.unwrap_or_else(|error| {
        tracing::debug!(%error, "the extensions of a host could not be read");
    });
}

async fn apply(
    extensions: Arc<HostExtensions>,
    change: Change,
) {
    extensions.hear(change).await.unwrap_or_else(|error| {
        tracing::warn!(%error, "an extension change could not be applied");
    });
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;

    use daemonapi::Frame;
    use serde_json::json;
    use tokio::sync::mpsc;

    use super::*;
    use crate::model::live::OutcomeSink;
    use crate::model::live::fleet::host_stream::scope::scope_hold::ScopeHold;
    use crate::model::live::state::State;
    use crate::test_support::state;

    const WIRE: &str = include_str!("../../../../../../../../../testdata/wire.json");

    fn found(
        state: State,
        host: &str,
    ) -> bool {
        of(&Hub::new(state, Arc::new(|| {})), host).is_some()
    }

    #[test]
    fn only_a_followed_host_has_extensions_to_read() {
        for (host, followed) in [("local", true), ("gone", false)] {
            assert_eq!(found(state().0, host), followed, "{host}");
        }
    }

    fn wired() -> String {
        let cases: Value = serde_json::from_str(WIRE).unwrap();
        let cases = cases["frames"].as_array().unwrap();
        let found = cases
            .iter()
            .find(|case| case["name"] == "signal extension.event");
        found.expect("the frame the daemon sends")["wire"].to_string()
    }

    fn heard(frames: &[String]) -> Vec<Outcome> {
        let heard = Arc::new(Mutex::new(Vec::new()));
        let log = Arc::clone(&heard);
        let sink: OutcomeSink = Arc::new(move |outcome| log.lock().unwrap().push(outcome));
        let hub = Hub::new(state().0, Arc::new(|| {}));
        let (outgoing, _sent) = mpsc::unbounded_channel();
        let mut held = ScopeHold::new(&hub, "local", sink);
        held.sync(&outgoing);
        for frame in frames {
            held.hear(&Frame::decode(frame).unwrap(), &outgoing);
        }
        std::mem::take(&mut *heard.lock().unwrap())
    }

    #[tokio::test]
    async fn the_daemons_event_signal_yields_the_outcome_and_a_malformed_one_nothing() {
        let sent = wired().replace("space:s1", "space:p");
        let event = Outcome::ExtensionEvent {
            host: "local".into(),
            extension: "git".into(),
            space: "p".into(),
            name: "git.review-changed".into(),
            payload: json!({"thread": "t-ready"}),
        };
        let nameless = sent.replace("\"name\":", "\"title\":");
        let ownerless = sent.replace("\"id\":\"git\"", "\"id\":\"\"");
        assert_eq!(heard(&[sent]), [event]);
        assert_eq!(heard(&[nameless, ownerless]), []);
    }
}

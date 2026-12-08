use std::sync::{Arc, Mutex};
use std::time::Duration;

use daemonapi::{Connection, Dial};
use protocol::DaemonTransport;
use sidebar::{HostId, HostSpaces as _, ScopeSync};
use tokio::runtime::Handle;
use tokio::sync::{Notify, mpsc};

use super::{FakeDaemon, OnceDial, desk, frames};
use crate::live::{Follower, HostSpec, Hub, Outcome, State};
use crate::store::{Ports, Store};

const STUCK: Duration = Duration::from_secs(5);

type Opened = Arc<Mutex<Vec<Outcome>>>;

pub(crate) struct StoreRig {
    pub(crate) data: Store,
    pub(crate) daemon: Arc<FakeDaemon>,
    frames_in: mpsc::Sender<String>,
    requests: mpsc::UnboundedReceiver<String>,
    changed: Arc<Notify>,
    opened: Opened,
}

fn entity_texts() -> Vec<String> {
    frames()
        .into_iter()
        .filter_map(|frame| match frame {
            daemonapi::Frame::Entity { kind, id, data, .. } => Some(
                serde_json::json!({"t": "entity", "scope": "projects", "kind": kind, "id": id, "v": 1, "data": data})
                    .to_string(),
            ),
            _ => None,
        })
        .collect()
}

fn local_spec() -> HostSpec {
    HostSpec {
        id: "local".into(),
        name: "This computer".into(),
        endpoint: None,
    }
}

fn answering() -> Arc<FakeDaemon> {
    let daemon = FakeDaemon::shared();
    daemon.ok(
        "GET",
        "/v0/settings/chat/providers",
        r#"[{"id":"claude","enabled":true,"connected":true}]"#,
    );
    daemon.ok("POST", "/v0/projects/p/home/chats", "{}");
    daemon
}

async fn reached(
    hub: &Hub,
    changed: &Notify,
    ready: impl Fn(&State) -> bool,
) {
    while !hub.read(&ready) {
        changed.notified().await;
    }
}

impl StoreRig {
    pub(crate) fn start() -> Self {
        let daemon = answering();
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let (frames_in, incoming) = mpsc::channel(64);
        let (outgoing, requests) = mpsc::unbounded_channel();
        let (changed, opened) = (Arc::new(Notify::new()), Opened::default());
        let (wake, keep) = (Arc::clone(&changed), Arc::clone(&opened));
        let dial: Arc<dyn Dial> = Arc::new(OnceDial::of(Connection { incoming, outgoing }));
        let wiring = Ports {
            desk: desk(),
            signal: Arc::new(move || wake.notify_one()),
            outcome: Arc::new(move |outcome| keep.lock().unwrap().push(outcome)),
        };
        let hosts = vec![(local_spec(), dial)];
        let data = Store::start_with(&Handle::current(), &transport, hosts, wiring);
        Self {
            data,
            daemon,
            frames_in,
            requests,
            changed,
            opened,
        }
    }

    pub(crate) async fn hear_the_space(&mut self) {
        self.send(r#"{"t":"ready","epoch":"e"}"#).await;
        self.requests.recv().await.unwrap();
        for text in entity_texts() {
            self.send(&text).await;
        }
        self.send(r#"{"t":"synced","scope":"projects","unread":[]}"#)
            .await;
        let view = self.data.view(Follower::MAIN);
        while view.sync_on(&HostId::from("local")) != ScopeSync::Ready {
            self.changed.notified().await;
        }
    }

    pub(crate) async fn until(
        &self,
        ready: impl Fn(&State) -> bool,
    ) -> bool {
        let reached = reached(&self.data.hub, &self.changed, ready);
        tokio::time::timeout(STUCK, reached).await.is_ok()
    }

    pub(crate) async fn next_request(&mut self) -> Option<String> {
        let asked = tokio::time::timeout(STUCK, self.requests.recv()).await;
        asked.ok().flatten()
    }

    pub(crate) async fn send(
        &self,
        frame: &str,
    ) {
        self.frames_in.send(frame.to_owned()).await.unwrap();
    }

    fn opened_first(&self) -> Option<Outcome> {
        self.opened.lock().unwrap().first().cloned()
    }

    pub(crate) async fn first_opened(&self) -> Outcome {
        while self.opened_first().is_none() {
            self.changed.notified().await;
        }
        self.opened_first().unwrap()
    }
}

use std::collections::VecDeque;
use std::sync::{Arc, Mutex};
use std::time::Duration;

use daemonapi::{Connection, Dial, Opening};
use tokio::sync::{Notify, mpsc};

use crate::live::fleet::host_stream::HostStream;
use crate::live::fleet::stream_control::StreamControl;
use crate::live::held::HostSlot;
use crate::live::held::HostSpec;
use crate::live::state::{Hub, State};
use crate::test_support::{FakeDaemon, local};

pub(super) const READY: &str = r#"{"t":"ready","epoch":"e"}"#;
pub(super) const SYNCED: &str = r#"{"t":"synced","scope":"projects","unread":[]}"#;
pub(super) const LISTING_DEADLINE: Duration = Duration::from_secs(5);
pub(super) const CHAT: &str = r#"{"t":"entity","scope":"projects","kind":"chat","id":"c","v":1,"data":{"id":"c","projectId":"p","workspaceId":"w"}}"#;

pub(super) fn refused_when_empty(next: Option<Connection>) -> daemonapi::Result<Connection> {
    next.ok_or_else(|| daemonapi::Error::Stream("no more connections".into()))
}

struct Script(Mutex<VecDeque<Connection>>);

impl Dial for Script {
    fn open(&self) -> Opening<'_> {
        let next = self.0.lock().ok().and_then(|mut queue| queue.pop_front());
        Box::pin(std::future::ready(refused_when_empty(next)))
    }
}

pub(super) struct Peer {
    pub(super) frames: mpsc::Sender<String>,
    pub(super) requests: mpsc::UnboundedReceiver<String>,
}

pub(super) fn pair() -> (Connection, Peer) {
    let (frames, incoming) = mpsc::channel(64);
    let (outgoing, requests) = mpsc::unbounded_channel();
    (Connection { incoming, outgoing }, Peer { frames, requests })
}

pub(super) fn project(id: &str) -> String {
    format!(
        r#"{{"t":"entity","scope":"projects","kind":"project","id":"{id}","v":1,"data":{{"id":"{id}","name":"{id}"}}}}"#
    )
}

pub(super) struct Rig {
    pub(super) hub: Arc<Hub>,
    changed: Arc<Notify>,
    pub(super) controls: mpsc::UnboundedSender<StreamControl>,
    pub(super) redial: Arc<Notify>,
}

pub(super) fn start(connections: Vec<Connection>) -> Rig {
    start_on(connections, FakeDaemon::shared())
}

pub(super) fn start_on(
    connections: Vec<Connection>,
    daemon: Arc<FakeDaemon>,
) -> Rig {
    start_dialling(Arc::new(Script(Mutex::new(connections.into()))), daemon)
}

pub(super) fn start_dialling(
    dial: Arc<dyn Dial>,
    daemon: Arc<FakeDaemon>,
) -> Rig {
    let changed = Arc::new(Notify::new());
    let wake = Arc::clone(&changed);
    let client = daemonapi::Client::new(daemon, local());
    let spec = HostSpec {
        id: "local".into(),
        name: "L".into(),
        endpoint: None,
    };
    let hub = Hub::new(
        State::new(vec![HostSlot::new(spec, client.clone())]),
        Arc::new(move || wake.notify_one()),
    );
    let (controls, inbox) = mpsc::unbounded_channel();
    let redial = Arc::new(Notify::new());
    let stream = HostStream {
        hub: Arc::clone(&hub),
        host: "local".into(),
        dial,
        client,
        outcome: Arc::new(|_| {}),
        redial: Arc::clone(&redial),
    };
    tokio::spawn(stream.run(inbox));
    Rig {
        hub,
        changed,
        controls,
        redial,
    }
}

async fn wait_until(
    hub: &Hub,
    changed: &Notify,
    ready: impl Fn(&State) -> bool,
) {
    while !hub.read(&ready) {
        changed.notified().await;
    }
}

impl Rig {
    pub(super) async fn until(
        &self,
        ready: impl Fn(&State) -> bool,
    ) {
        wait_until(&self.hub, &self.changed, ready).await;
    }
}

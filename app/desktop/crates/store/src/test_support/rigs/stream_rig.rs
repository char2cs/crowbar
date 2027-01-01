use std::collections::VecDeque;
use std::sync::{Arc, Mutex};
use std::time::Duration;

use daemonapi::{Connection, Dial, Opening};
use tokio::sync::{Notify, mpsc, oneshot};

use crate::model::live::FleetWiring;
use crate::model::live::HostSpec;
use crate::model::live::StreamControl;
use crate::model::live::fleet::host_stream::HostStream;
use crate::model::live::{Hub, State};
use crate::model::live::{Outcome, Presence};
use crate::test_support::{FakeDaemon, local};

const FRAME_BUFFER: usize = 64;

pub(crate) fn refused_when_empty(next: Option<Connection>) -> daemonapi::Result<Connection> {
    next.ok_or_else(|| daemonapi::Error::Stream("no more connections".into()))
}

pub(crate) struct Script(Mutex<VecDeque<Connection>>);

impl Dial for Script {
    fn open(&self) -> Opening<'_> {
        let next = self.0.lock().ok().and_then(|mut queue| queue.pop_front());
        Box::pin(std::future::ready(refused_when_empty(next)))
    }
}

pub(crate) struct Peer {
    pub(crate) frames: mpsc::Sender<String>,
    pub(crate) requests: mpsc::UnboundedReceiver<String>,
    pub(crate) refusing: oneshot::Sender<daemonapi::Error>,
}

pub(crate) async fn send_all(
    peer: &Peer,
    frames: [&str; 2],
) {
    for frame in frames {
        peer.frames.send(frame.into()).await.unwrap();
    }
}

pub(crate) fn pair() -> (Connection, Peer) {
    let (frames, incoming) = mpsc::channel(FRAME_BUFFER);
    let (outgoing, requests) = mpsc::unbounded_channel();
    let (refusing, refusal) = oneshot::channel();
    let connection = Connection {
        incoming,
        outgoing,
        refusal,
    };
    let peer = Peer {
        frames,
        requests,
        refusing,
    };
    (connection, peer)
}

pub(crate) const LONGEST_WAIT: Duration = Duration::from_secs(30);
pub(crate) const READY: &str = r#"{"t":"ready","epoch":"e"}"#;
pub(crate) const SYNCED: &str = r#"{"t":"synced","scope":"spaces","unread":[]}"#;

pub(crate) fn project(id: &str) -> String {
    format!(
        r#"{{"t":"entity","scope":"spaces","kind":"space","id":"{id}","v":1,"data":{{"id":"{id}","name":"{id}"}}}}"#
    )
}

pub(crate) struct Rig {
    pub(crate) hub: Arc<Hub>,
    pub(crate) changed: Arc<Notify>,
    pub(crate) controls: mpsc::UnboundedSender<StreamControl>,
    pub(crate) redial: Arc<Notify>,
    pub(crate) presence: Presence,
    pub(crate) outcomes: mpsc::UnboundedReceiver<Outcome>,
}

pub(crate) fn quiet_wiring(transport: &Arc<dyn protocol::DaemonTransport>) -> FleetWiring<'_> {
    FleetWiring {
        transport,
        outcome: Arc::new(|_| {}),
        longest_wait: LONGEST_WAIT,
    }
}

pub(crate) fn start(connections: Vec<Connection>) -> Rig {
    start_on(connections, FakeDaemon::shared())
}

pub(crate) fn start_on(
    connections: Vec<Connection>,
    daemon: Arc<FakeDaemon>,
) -> Rig {
    start_dialling(Arc::new(Script(Mutex::new(connections.into()))), daemon)
}

fn spec() -> HostSpec {
    HostSpec {
        id: "local".into(),
        name: "L".into(),
        endpoint: None,
    }
}

pub(crate) fn start_dialling(
    dial: Arc<dyn Dial>,
    daemon: Arc<FakeDaemon>,
) -> Rig {
    let changed = Arc::new(Notify::new());
    let wake = Arc::clone(&changed);
    let client = daemonapi::Client::new(daemon, local());
    let slot = crate::test_support::slot_on(spec(), client.clone());
    let hub = Hub::new(State::new(vec![slot]), Arc::new(move || wake.notify_one()));
    let (controls, inbox) = mpsc::unbounded_channel();
    let redial = Arc::new(Notify::new());
    let presence = Presence::default();
    let (told, outcomes) = mpsc::unbounded_channel();
    let stream = HostStream {
        hub: Arc::clone(&hub),
        host: "local".into(),
        dial,
        client,
        outcome: Arc::new(move |outcome| told.send(outcome).unwrap_or_default()),
        footers: Arc::new(crate::footer::Footers::new(
            &tokio::runtime::Handle::current(),
            Arc::new(|_| {}),
        )),
        redial: Arc::clone(&redial),
        presence: presence.clone(),
        longest_wait: LONGEST_WAIT,
    };
    tokio::spawn(stream.run(inbox));
    Rig {
        hub,
        changed,
        controls,
        redial,
        presence,
        outcomes,
    }
}

pub(crate) async fn asked(
    daemon: &FakeDaemon,
    path: &str,
) {
    while daemon.seen().iter().all(|seen| seen.path != path) {
        tokio::task::yield_now().await;
    }
}

pub(crate) async fn wait_until(
    hub: &Hub,
    changed: &Notify,
    ready: impl Fn(&State) -> bool,
) {
    while !hub.read(&ready) {
        changed.notified().await;
    }
}

pub(crate) fn old_replaced_by_new(state: &State) -> bool {
    let projects = &state.hosts[0].store.spaces;
    projects.get("new").is_some() && projects.get("old").is_none()
}

impl Rig {
    pub(crate) async fn until(
        &self,
        ready: impl Fn(&State) -> bool,
    ) {
        wait_until(&self.hub, &self.changed, ready).await;
    }
}

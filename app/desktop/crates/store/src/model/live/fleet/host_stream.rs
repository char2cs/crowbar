mod host_stream_event;
mod icon_ask;
mod icon_fetch;
mod icon_fetch_event;
pub(crate) mod link;
pub(crate) mod scope;

use std::sync::Arc;
use std::time::{Duration, Instant};

use daemonapi::{Connection, Dial, Frame};
use serde_json::json;
use tokio::sync::{Notify, mpsc, oneshot};

use crate::extensions::Announcement;
use crate::footer::Footers;
use crate::journal_sink::emit;
use crate::model::live::OutcomeSink;
use crate::model::live::Presence;
use crate::model::live::fleet::host_stream::host_stream_event::HostStreamEvent;
use crate::model::live::fleet::host_stream::link::backoff::Backoff;
use crate::model::live::fleet::host_stream::link::ended::Ended;
use crate::model::live::fleet::host_stream::link::step::{Step, next_step};
use crate::model::live::fleet::host_stream::scope::extension_reads;
use crate::model::live::fleet::host_stream::scope::scope_hold::ScopeHold;
use crate::model::live::fleet::host_stream::scope::terminal_offer::read_terminal_support;
use crate::model::live::fleet::stream::stream_control::StreamControl;
use crate::model::live::held::LinkState;
use crate::model::live::held::SPACES_SCOPE;
use crate::model::live::panel_loader::followed_ask;
use crate::model::live::state::Hub;

const RESYNC: &str = "resync";

pub(crate) struct HostStream {
    pub(crate) hub: Arc<Hub>,
    pub(crate) host: String,
    pub(crate) dial: Arc<dyn Dial>,
    pub(crate) client: daemonapi::Client,
    pub(crate) outcome: OutcomeSink,
    pub(crate) footers: Arc<Footers>,
    pub(crate) redial: Arc<Notify>,
    pub(crate) presence: Presence,
    pub(crate) longest_wait: Duration,
}

impl HostStream {
    pub(crate) async fn run(
        self,
        mut controls: mpsc::UnboundedReceiver<StreamControl>,
    ) {
        let mut backoff = Backoff::up_to(self.longest_wait);
        self.set_link(LinkState::Connecting);
        while !matches!(
            self.cycle(&mut controls, &mut backoff).await,
            Ended::Stopped
        ) {}
    }

    fn now(&self) -> Instant {
        self.hub.read(|state| state.clock.now())
    }

    fn set_link(
        &self,
        link: LinkState,
    ) {
        self.hub.edit(|state| state.link(&self.host, link));
    }

    async fn session(
        &self,
        connection: Connection,
        controls: &mut mpsc::UnboundedReceiver<StreamControl>,
        backoff: &mut Backoff,
    ) -> Ended {
        let Connection {
            mut incoming,
            outgoing,
            refusal,
        } = connection;
        let mut files = None;
        let owing = self.hub.edit(|state| {
            state.begin_snapshot(&self.host);
            let slot = state.host_mut(&self.host);
            slot.map_or_default(|slot| Arc::clone(&slot.owing))
        });
        loop {
            match next_step(&mut incoming, controls, &owing).await {
                Step::Frame(None) => return self.ended_by(refusal).await,
                Step::Frame(Some(text)) => self.on_text(&text, (&outgoing, &mut files), backoff),
                Step::Control(Some(control)) => self.steer(control, (&outgoing, &mut files)),
                Step::Control(None) => return Ended::Stopped,
                Step::Owing => ScopeHold::ask_anew((&self.hub, &self.host), &outgoing),
            }
        }
    }

    async fn ended_by(
        &self,
        refusal: oneshot::Receiver<daemonapi::Error>,
    ) -> Ended {
        let refusal = refusal.await;
        refusal.map_or(Ended::Dropped, |error| self.unopened(&error))
    }

    fn steer(
        &self,
        control: StreamControl,
        (outgoing, files): Wire<'_>,
    ) {
        match control {
            StreamControl::Resubscribe => self.subscribe(outgoing),
            StreamControl::FollowScopes => ScopeHold::sync_held(files, outgoing),
        }
    }

    fn on_text(
        &self,
        text: &str,
        wire: Wire<'_>,
        backoff: &mut Backoff,
    ) {
        let decoded = Frame::decode(text).inspect_err(|error| {
            tracing::warn!(host = %self.host, %error, "a stream frame was unreadable and skipped");
        });
        let Ok(frame) = decoded else {
            return;
        };
        if matches!(frame, Frame::Ready { .. }) {
            backoff.ready(self.now());
        }
        if let Some(change) = Announcement::change(text) {
            extension_reads::hear(&self.hub, (&self.host, change));
        }
        self.react(frame, wire);
    }

    fn react(
        &self,
        frame: Frame,
        (outgoing, files): Wire<'_>,
    ) {
        self.footers.hear(&self.host, &frame);
        if files.iter().any(|held| held.hear(&frame, outgoing)) {
            return;
        }
        let host = self.host.as_str();
        match &frame {
            Frame::Ready { .. } => self.on_ready(frame, (outgoing, files)),
            Frame::Closed { scope, reason, .. } if scope == SPACES_SCOPE && reason == RESYNC => {
                self.subscribe(outgoing);
                extension_reads::read(&self.hub, &self.host);
            },
            Frame::Closed {
                scope,
                reason,
                problem,
            } => emit(&HostStreamEvent::Closed {
                host,
                scope,
                reason,
                problem: problem.as_ref(),
            }),
            Frame::Error { problem } => emit(&HostStreamEvent::Refused { host, problem }),
            _ => {
                self.apply(frame);
                ScopeHold::sync_held(files, outgoing);
            },
        }
    }

    fn on_ready(
        &self,
        frame: Frame,
        (outgoing, files): Wire<'_>,
    ) {
        let is_back = self.was_known();
        self.set_link(LinkState::Live);
        self.apply(frame);
        self.subscribe(outgoing);
        let held = files.insert(ScopeHold::new(
            &self.hub,
            &self.host,
            Arc::clone(&self.outcome),
        ));
        held.sync(outgoing);
        self.learn_providers();
        if is_back {
            return extension_reads::read_again(&self.hub, &self.host, &self.outcome);
        }
        extension_reads::read(&self.hub, &self.host);
    }

    fn learn_providers(&self) {
        let hub = Arc::clone(&self.hub);
        let host = self.host.clone();
        let client = self.client.clone();
        tokio::spawn(async move {
            read_terminal_support(&hub, &host, &client).await;
        });
    }

    fn apply(
        &self,
        frame: Frame,
    ) {
        self.hub.apply(&self.host, frame);
        let handle = tokio::runtime::Handle::current();
        followed_ask::ask(&self.hub, (&handle, &self.outcome));
        icon_fetch::follow(&self.hub, &self.host, &self.client);
    }

    fn subscribe(
        &self,
        outgoing: &mpsc::UnboundedSender<String>,
    ) {
        self.hub.edit(|state| state.begin_snapshot(&self.host));
        let request = json!({"op": "sub", "scope": SPACES_SCOPE}).to_string();
        if outgoing.send(request).is_err() {
            tracing::debug!(host = %self.host, "the stream closed before the subscription went out");
        }
    }
}

type Wire<'a> = (&'a mpsc::UnboundedSender<String>, &'a mut Option<ScopeHold>);

#[cfg(test)]
mod tests {
    use std::sync::{Arc, Mutex};
    use std::time::Duration;

    use daemonapi::Opening;

    use super::*;
    use crate::model::live::Follower;
    use crate::model::live::state::State;
    use crate::test_support::rigs::stream_rig::*;
    use crate::test_support::{FakeDaemon, main_panel};

    #[tokio::test(start_paused = true)]
    async fn ready_subscribes_and_the_snapshot_syncs_the_host() {
        let (connection, mut peer) = pair();
        let rig = start(vec![connection]);
        peer.frames.send(READY.into()).await.unwrap();
        let request = peer.requests.recv().await.unwrap();
        assert_eq!(request, r#"{"op":"sub","scope":"spaces"}"#);
        assert_eq!(peer.requests.recv().await.unwrap(), OPERATIONS_SUB);
        peer.frames.send(project("p")).await.unwrap();
        peer.frames.send(SYNCED.into()).await.unwrap();
        rig.until(|state| state.hosts[0].store.synced() && state.hosts[0].link == LinkState::Live)
            .await;
        assert!(
            rig.hub
                .read(|state| state.hosts[0].store.spaces.get("p").is_some())
        );
        assert_eq!(peer.requests.recv().await.unwrap(), TREE_SUB);
        rig.controls.send(StreamControl::Resubscribe).unwrap();
        assert_eq!(
            peer.requests.recv().await.unwrap(),
            r#"{"op":"sub","scope":"spaces"}"#,
            "a resubscribe asks again"
        );
    }

    #[tokio::test(start_paused = true)]
    async fn a_dropped_socket_marks_the_host_down_then_a_redial_replaces_the_snapshot() {
        let (first, mut one) = pair();
        let (second, mut two) = pair();
        let rig = start(vec![first, second]);
        one.frames.send(READY.into()).await.unwrap();
        one.requests.recv().await.unwrap();
        one.frames.send(project("old")).await.unwrap();
        one.frames.send(SYNCED.into()).await.unwrap();
        rig.until(|state| state.hosts[0].store.spaces.get("old").is_some())
            .await;
        drop(one);
        rig.until(|state| state.hosts[0].link == LinkState::Down)
            .await;
        two.frames.send(READY.into()).await.unwrap();
        two.requests.recv().await.unwrap();
        two.frames.send(project("new")).await.unwrap();
        two.frames.send(SYNCED.into()).await.unwrap();
        rig.until(old_replaced_by_new).await;
    }

    const TREE_FOLDER: &str = r#"{"t":"entity","scope":"space:p","kind":"folder","id":"f","v":1,"data":{"id":"f","spaceId":"p"}}"#;
    const OTHER_FOLDER: &str = r#"{"t":"entity","scope":"space:p","kind":"folder","id":"g","v":1,"data":{"id":"g","spaceId":"p"}}"#;
    const TREE_SYNCED: &str = r#"{"t":"synced","scope":"space:p"}"#;
    const TREE_RESYNC: &str = r#"{"t":"closed","scope":"space:p","reason":"resync"}"#;
    const TREE_SUB: &str = r#"{"op":"sub","scope":"space:p"}"#;
    const OPERATIONS_SUB: &str = r#"{"op":"sub","scope":"operations"}"#;

    fn folder_ids(state: &State) -> Vec<String> {
        let mut ids: Vec<String> = state.hosts[0]
            .store
            .folders
            .values()
            .map(|folder| folder.id.clone())
            .collect();
        ids.sort();
        ids
    }

    #[tokio::test(start_paused = true)]
    async fn a_resynced_tree_is_subscribed_again_and_its_next_snapshot_replaces_the_rows() {
        let (connection, mut peer) = pair();
        let rig = start(vec![connection]);
        peer.frames.send(READY.into()).await.unwrap();
        peer.requests.recv().await.unwrap();
        assert_eq!(peer.requests.recv().await.unwrap(), OPERATIONS_SUB);
        peer.frames.send(project("p")).await.unwrap();
        peer.frames.send(SYNCED.into()).await.unwrap();
        assert_eq!(peer.requests.recv().await.unwrap(), TREE_SUB);
        send_all(&peer, [TREE_FOLDER, TREE_SYNCED]).await;
        rig.until(|state| folder_ids(state) == ["f"]).await;
        peer.frames.send(TREE_RESYNC.into()).await.unwrap();
        assert_eq!(peer.requests.recv().await.unwrap(), TREE_SUB);
        send_all(&peer, [OTHER_FOLDER, TREE_SYNCED]).await;
        rig.until(|state| folder_ids(state) == ["g"]).await;
    }

    async fn next_request(peer: &mut Peer) -> String {
        peer.requests.recv().await.unwrap()
    }

    #[tokio::test(start_paused = true)]
    async fn the_tree_of_the_shown_space_is_asked_before_that_of_another() {
        let (connection, mut peer) = pair();
        let rig = start(vec![connection]);
        rig.hub.edit(|state| state.spaces.choose("local", "p"));
        peer.frames.send(READY.into()).await.unwrap();
        next_request(&mut peer).await;
        assert_eq!(next_request(&mut peer).await, OPERATIONS_SUB);
        send_all(&peer, [&project("a"), &project("p")]).await;
        peer.frames.send(SYNCED.into()).await.unwrap();
        assert_eq!(next_request(&mut peer).await, TREE_SUB);
        assert_eq!(
            next_request(&mut peer).await,
            r#"{"op":"sub","scope":"space:a"}"#
        );
    }

    const TREE_THREAD: &str = r#"{"t":"entity","scope":"space:p","kind":"thread","id":"t","v":1,"data":{"thread":"t","spaceId":"p"}}"#;

    fn tree_ids(state: &State) -> (Vec<String>, bool) {
        let thread = state.hosts[0].store.threads.get("t").is_some();
        (folder_ids(state), thread)
    }

    async fn synced_tree(
        peer: &mut Peer,
        rows: &[&str],
    ) {
        peer.frames.send(READY.into()).await.unwrap();
        peer.frames.send(project("p")).await.unwrap();
        peer.frames.send(SYNCED.into()).await.unwrap();
        while peer.requests.recv().await.unwrap() != TREE_SUB {}
        for row in rows {
            peer.frames.send((*row).into()).await.unwrap();
        }
        peer.frames.send(TREE_SYNCED.into()).await.unwrap();
    }

    #[tokio::test(start_paused = true)]
    async fn rows_resent_after_a_lost_link_stay_and_one_not_resent_goes() {
        let (first, mut one) = pair();
        let (second, mut two) = pair();
        let rig = start(vec![first, second]);
        synced_tree(&mut one, &[TREE_FOLDER, OTHER_FOLDER, TREE_THREAD]).await;
        rig.until(|state| tree_ids(state) == (vec!["f".into(), "g".into()], true))
            .await;
        drop(one);
        rig.until(|state| state.hosts[0].link == LinkState::Down)
            .await;
        synced_tree(&mut two, &[TREE_FOLDER, TREE_THREAD]).await;
        two.frames.send(SECOND_SYNC.into()).await.unwrap();
        rig.until(|state| state.hosts[0].store.spaces.get("q").is_some())
            .await;
        assert_eq!(rig.hub.read(tree_ids), (vec!["f".into()], true));
    }

    const SECOND_SYNC: &str =
        r#"{"t":"entity","scope":"spaces","kind":"space","id":"q","v":1,"data":{"id":"q"}}"#;

    const PATIENCE: Duration = Duration::from_secs(5);
    const THREAD: &str = r#"{"t":"entity","scope":"space:p","kind":"thread","id":"c","v":1,"data":{"thread":"c","spaceId":"p"}}"#;

    #[tokio::test(start_paused = true)]
    async fn a_thread_followed_before_its_host_knew_it_is_listed_once_it_arrives() {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", "/v1/threads/c/files/tree?path=.", "[]");
        let (connection, mut peer) = pair();
        let rig = start_on(vec![connection], daemon);
        rig.hub
            .edit(|state| state.panels.follow(Follower::MAIN, Some("c".into())));
        peer.frames.send(READY.into()).await.unwrap();
        peer.requests.recv().await.unwrap();
        peer.frames.send(THREAD.into()).await.unwrap();
        peer.frames.send(SYNCED.into()).await.unwrap();
        let listed = rig.until(|state| main_panel(state).listings.contains_key(""));
        tokio::time::timeout(PATIENCE, listed)
            .await
            .expect("the root is listed");
    }

    #[derive(Clone, Copy, Debug)]
    enum Ending {
        NoConnection,
        ControlsDropped,
    }

    async fn no_connection_is_down() -> bool {
        let rig = start(Vec::new());
        rig.until(|state| state.hosts[0].link == LinkState::Down)
            .await;
        true
    }

    async fn dropped_controls_stop_the_stream() -> bool {
        let (connection, mut peer) = pair();
        let rig = start(vec![connection]);
        peer.frames.send(READY.into()).await.unwrap();
        peer.requests.recv().await.unwrap();
        peer.requests.recv().await.unwrap();
        drop(rig.controls);
        peer.requests.recv().await.is_none()
    }

    async fn each_holds(cases: [Ending; 2]) {
        for ending in cases {
            let held = match ending {
                Ending::NoConnection => no_connection_is_down().await,
                Ending::ControlsDropped => dropped_controls_stop_the_stream().await,
            };
            assert!(held, "{ending:?}");
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_stream_that_cannot_dial_is_down_and_one_without_controls_stops() {
        let cases = [Ending::NoConnection, Ending::ControlsDropped];
        each_holds(cases).await;
    }

    #[derive(Default)]
    struct Unreachable {
        hub: std::sync::OnceLock<Arc<Hub>>,
        seen: Mutex<Vec<LinkState>>,
        dialled: Notify,
    }

    impl Dial for Unreachable {
        fn open(&self) -> Opening<'_> {
            let link = self
                .hub
                .get()
                .map(|hub| hub.read(|state| state.hosts[0].link));
            self.seen.lock().unwrap().extend(link);
            self.dialled.notify_one();
            Box::pin(std::future::ready(refused_when_empty(None)))
        }
    }

    async fn links_at(
        dial: &Unreachable,
        dials: usize,
    ) -> Vec<LinkState> {
        while dial.seen.lock().unwrap().len() < dials {
            dial.dialled.notified().await;
        }
        dial.seen.lock().unwrap().clone()
    }

    #[tokio::test(start_paused = true)]
    async fn a_host_stays_down_while_it_is_dialled_again() {
        let dial = Arc::new(Unreachable::default());
        let rig = start_dialling(Arc::clone(&dial) as Arc<dyn Dial>, FakeDaemon::shared());
        dial.hub.set(Arc::clone(&rig.hub)).ok();
        let seen = links_at(&dial, 3).await;
        let down = LinkState::Down;
        assert_eq!(seen, [LinkState::Connecting, down, down]);
    }

    #[tokio::test(start_paused = true)]
    async fn redial_ends_the_backoff_wait_without_advancing_time() {
        let dial = Arc::new(Unreachable::default());
        let rig = start_dialling(Arc::clone(&dial) as Arc<dyn Dial>, FakeDaemon::shared());
        dial.hub.set(Arc::clone(&rig.hub)).ok();
        links_at(&dial, 2).await;
        let pressed = tokio::time::Instant::now();
        rig.redial.notify_waiters();
        links_at(&dial, 3).await;
        assert_eq!(pressed.elapsed(), Duration::ZERO);
        links_at(&dial, 4).await;
        assert_eq!(
            pressed.elapsed(),
            Duration::from_millis(250),
            "the backoff starts over"
        );
    }

    struct Outdated(std::sync::atomic::AtomicUsize);

    impl Dial for Outdated {
        fn open(&self) -> Opening<'_> {
            self.0.fetch_add(1, std::sync::atomic::Ordering::SeqCst);
            let refusal = daemonapi::Error::Refused {
                path: "/v1/hello".into(),
                status: 426,
                code: None,
                message: "Update Crowbar on this host".into(),
                data: Box::default(),
            };
            Box::pin(std::future::ready(Err(refusal)))
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_host_to_update_is_asked_again_as_one_that_is_down_is() {
        let dial = Arc::new(Outdated(std::sync::atomic::AtomicUsize::new(0)));
        let rig = start_dialling(Arc::clone(&dial) as Arc<dyn Dial>, FakeDaemon::shared());
        rig.until(|state| state.hosts[0].link == LinkState::UpdateRequired)
            .await;
        let opened = || dial.0.load(std::sync::atomic::Ordering::SeqCst);
        tokio::time::sleep(Duration::from_secs(120)).await;
        assert!(opened() > 1, "an updated host is found without a restart");
        assert_eq!(
            rig.hub.read(|state| state.hosts[0].link),
            LinkState::UpdateRequired
        );
    }

    struct RefusedUpgrade;

    impl Dial for RefusedUpgrade {
        fn open(&self) -> Opening<'_> {
            Box::pin(std::future::ready(Ok(pair().0)))
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_stream_refused_twice_reads_as_spaces_that_could_not_load() {
        let rig = start_dialling(Arc::new(RefusedUpgrade), FakeDaemon::shared());
        tokio::time::sleep(Duration::from_secs(5)).await;
        assert!(rig.hub.read(|state| state.hosts[0].snapshot_failures) >= 2);
    }

    #[tokio::test(start_paused = true)]
    async fn a_host_that_took_the_key_away_is_left_alone_until_it_is_called_again() {
        let (first, mut one) = pair();
        let (second, two) = pair();
        let (third, mut three) = pair();
        let rig = start(vec![first, second, third]);
        one.frames.send(READY.into()).await.unwrap();
        one.requests.recv().await.unwrap();
        let refusal = daemonapi::Error::Refused {
            path: "/v1/stream".into(),
            status: 401,
            code: None,
            message: "the key was taken away".into(),
            data: Box::default(),
        };
        two.refusing.send(refusal).unwrap();
        drop((one, two.frames));
        let unpaired = rig.until(|state| state.hosts[0].link == LinkState::Unpaired);
        let told = tokio::time::timeout(PATIENCE, unpaired).await;
        told.expect("the removal is told");
        three.frames.send(READY.into()).await.unwrap();
        tokio::time::sleep(Duration::from_secs(120)).await;
        let link = rig.hub.read(|state| state.hosts[0].link);
        assert_eq!(link, LinkState::Unpaired, "nobody dialled again");
        rig.redial.notify_one();
        three.requests.recv().await.unwrap();
        rig.until(|state| state.hosts[0].link == LinkState::Live)
            .await;
    }

    const CONTRIBUTIONS_PATH: &str = "/v1/extensions/contributions";
    const GIT: &str = r#"{"extensions":[{"id":"git","name":"Git"}]}"#;
    const GIT_AND_DW: &str =
        r#"{"extensions":[{"id":"git","name":"Git"},{"id":"dw","name":"Flows"}]}"#;
    const NEWER_GIT: &str =
        r#"{"extensions":[{"id":"git","name":"Git 2"},{"id":"dw","name":"Flows"}]}"#;
    const RECORDS: &str = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#;
    const BUSY: &str = r#"{"success":false,"error":"busy","code":"daemon_migrating"}"#;
    const CHANGE: &str =
        r#"{"t":"signal","scope":"spaces","kind":"extension.changed","data":{"id":"git"}}"#;
    const RESYNCED: &str = r#"{"t":"closed","scope":"spaces","reason":"resync"}"#;
    const YIELDS: usize = 1000;

    #[derive(Clone, Copy, Debug)]
    enum Moment {
        Redialled,
        Resynced,
        Changed,
    }

    fn serve(
        daemon: &FakeDaemon,
        contributions: &str,
    ) {
        daemon.ok("GET", CONTRIBUTIONS_PATH, contributions);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
    }

    fn names(rig: &Rig) -> Vec<String> {
        let entries = rig.hub.read(|state| state.hosts[0].extensions.entries());
        entries.into_iter().map(|entry| entry.name).collect()
    }

    async fn named(
        rig: &Rig,
        expected: &[&str],
    ) {
        let mut left = YIELDS;
        while names(rig) != expected && left > 0 {
            left -= 1;
            tokio::task::yield_now().await;
        }
        assert_eq!(names(rig), expected);
    }

    async fn redialled(
        rig: &Rig,
        first: Peer,
        second: &Peer,
    ) {
        drop(first);
        rig.until(|state| state.hosts[0].link == LinkState::Down)
            .await;
        second.frames.send(READY.into()).await.unwrap();
        rig.until(|state| state.hosts[0].link == LinkState::Live)
            .await;
    }

    async fn happens(
        moment: Moment,
        (rig, first): (&Rig, Peer),
        second: &Peer,
    ) -> Option<Peer> {
        match moment {
            Moment::Redialled => {
                redialled(rig, first, second).await;
                None
            },
            Moment::Resynced => {
                first.frames.send(RESYNCED.into()).await.unwrap();
                Some(first)
            },
            Moment::Changed => {
                first.frames.send(CHANGE.into()).await.unwrap();
                Some(first)
            },
        }
    }

    type Reread = (Moment, &'static str, &'static [&'static str]);

    const REREADS: [Reread; 3] = [
        (Moment::Redialled, GIT_AND_DW, &["Git", "Flows"]),
        (Moment::Resynced, GIT_AND_DW, &["Git", "Flows"]),
        (Moment::Changed, NEWER_GIT, &["Git 2"]),
    ];

    async fn reads_again_at((moment, served, expected): Reread) {
        let daemon = FakeDaemon::shared();
        serve(&daemon, GIT);
        let (first, one) = pair();
        let (second, two) = pair();
        let rig = start_on(vec![first, second], Arc::clone(&daemon));
        one.frames.send(READY.into()).await.unwrap();
        named(&rig, &["Git"]).await;
        serve(&daemon, served);
        let _open = happens(moment, (&rig, one), &two).await;
        named(&rig, expected).await;
    }

    async fn reads_again_at_each(rereads: [Reread; 3]) {
        for reread in rereads {
            reads_again_at(reread).await;
        }
    }

    #[tokio::test(start_paused = true)]
    async fn extensions_are_read_on_every_connect_and_one_on_its_change() {
        reads_again_at_each(REREADS).await;
    }

    async fn retried_at(moment: Moment) {
        let daemon = FakeDaemon::shared();
        daemon.answer(("GET", "/v1/extensions"), 503, BUSY);
        let (first, one) = pair();
        let (second, two) = pair();
        let rig = start_on(vec![first, second], Arc::clone(&daemon));
        one.frames.send(READY.into()).await.unwrap();
        asked(&daemon, "/v1/extensions").await;
        assert_eq!(names(&rig).len(), 0, "{moment:?}");
        serve(&daemon, GIT);
        let _open = happens(moment, (&rig, one), &two).await;
        named(&rig, &["Git"]).await;
    }

    #[tokio::test(start_paused = true)]
    async fn a_first_read_that_failed_is_made_again_when_the_streams_are_reopened() {
        retried_at_each([Moment::Redialled, Moment::Resynced]).await;
    }

    async fn retried_at_each(moments: [Moment; 2]) {
        for moment in moments {
            retried_at(moment).await;
        }
    }
}

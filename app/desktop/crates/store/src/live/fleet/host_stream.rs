mod backoff;
mod ended;
mod file_change;
mod frames;
mod host_stream_event;
mod icon_ask;
mod icon_fetch;
mod scope_hold;
mod scope_wire;
mod step;
mod terminal_offer;
#[cfg(test)]
mod test_support;

use std::sync::Arc;

use daemonapi::{Connection, Dial};
use tokio::sync::{Notify, mpsc};

use crate::journal_sink::emit;
use crate::live::OutcomeSink;
use crate::live::fleet::host_stream::backoff::Backoff;
use crate::live::fleet::host_stream::ended::Ended;
use crate::live::fleet::host_stream::host_stream_event::HostStreamEvent;
use crate::live::fleet::host_stream::scope_hold::ScopeHold;
use crate::live::fleet::host_stream::step::{Step, next_step};
use crate::live::fleet::stream_control::StreamControl;
use crate::live::held::LinkState;
use crate::live::state::Hub;

pub(crate) struct HostStream {
    pub(crate) hub: Arc<Hub>,
    pub(crate) host: String,
    pub(crate) dial: Arc<dyn Dial>,
    pub(crate) client: daemonapi::Client,
    pub(crate) outcome: OutcomeSink,
    pub(crate) redial: Arc<Notify>,
}

impl HostStream {
    pub(crate) async fn run(
        self,
        mut controls: mpsc::UnboundedReceiver<StreamControl>,
    ) {
        let mut backoff = Backoff::default();
        self.set_link(LinkState::Connecting);
        while !matches!(
            self.cycle(&mut controls, &mut backoff).await,
            Ended::Stopped
        ) {}
    }

    async fn cycle(
        &self,
        controls: &mut mpsc::UnboundedReceiver<StreamControl>,
        backoff: &mut Backoff,
    ) -> Ended {
        let ended = self.connect_once(controls, backoff).await;
        if matches!(ended, Ended::Stopped) {
            return ended;
        }
        self.hub.edit(|state| {
            state.lose_snapshot(&self.host);
            state.link(&self.host, LinkState::Down);
        });
        tokio::select! {
            () = tokio::time::sleep(backoff.wait()) => {},
            () = self.redial.notified() => backoff.reset(),
        }
        ended
    }

    async fn connect_once(
        &self,
        controls: &mut mpsc::UnboundedReceiver<StreamControl>,
        backoff: &mut Backoff,
    ) -> Ended {
        let error = match self.dial.open().await {
            Ok(connection) => return self.session(connection, controls, backoff).await,
            Err(error) => error,
        };
        emit(&HostStreamEvent::Unopened {
            host: &self.host,
            error: &error,
        });
        Ended::Dropped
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
        } = connection;
        let mut files = None;
        loop {
            match next_step(&mut incoming, controls).await {
                Step::Frame(None) => return Ended::Dropped,
                Step::Frame(Some(text)) => self.on_text(&text, (&outgoing, &mut files), backoff),
                Step::Control(Some(control)) => self.steer(control, (&outgoing, &mut files)),
                Step::Control(None) => return Ended::Stopped,
            }
        }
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
}

type Wire<'a> = (&'a mpsc::UnboundedSender<String>, &'a mut Option<ScopeHold>);

#[cfg(test)]
mod tests {
    use std::sync::{Arc, Mutex};
    use std::time::Duration;

    use daemonapi::Opening;

    use super::*;
    use crate::live::Follower;
    use crate::live::fleet::host_stream::test_support::{
        CHAT, LISTING_DEADLINE, Peer, READY, SYNCED, pair, project, refused_when_empty, start,
        start_dialling,
    };
    use crate::live::state::State;
    use crate::test_support::FakeDaemon;

    fn old_replaced_by_new(state: &State) -> bool {
        let projects = &state.hosts[0].store.projects;
        projects.get("new").is_some() && projects.get("old").is_none()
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
        rig.until(|state| state.hosts[0].store.projects.get("old").is_some())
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

    const FORGE: &str = r#"{"op":"sub","scope":"forge:w"}"#;

    async fn until_asked(
        peer: &mut Peer,
        wanted: &str,
    ) {
        while peer.requests.recv().await.unwrap() != wanted {}
    }

    async fn forge_asked(peer: &mut Peer) {
        peer.frames.send(READY.into()).await.unwrap();
        peer.frames.send(CHAT.into()).await.unwrap();
        peer.frames.send(SYNCED.into()).await.unwrap();
        tokio::time::timeout(LISTING_DEADLINE, until_asked(peer, FORGE))
            .await
            .expect("the forge scope is asked for");
    }

    #[tokio::test(start_paused = true)]
    async fn a_reconnected_stream_holds_the_followed_chats_forge_scope_again() {
        let (first, mut one) = pair();
        let (second, mut two) = pair();
        let rig = start(vec![first, second]);
        rig.hub
            .edit(|state| state.panels.follow(Follower::MAIN, Some("c".into())));
        forge_asked(&mut one).await;
        drop(one);
        forge_asked(&mut two).await;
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
            Duration::from_secs(1),
            "the backoff starts over"
        );
    }
}

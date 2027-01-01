use tokio::sync::mpsc;

use crate::journal_sink::emit;
use crate::model::live::fleet::host_stream::HostStream;
use crate::model::live::fleet::host_stream::host_stream_event::HostStreamEvent;
use crate::model::live::fleet::host_stream::link::backoff::Backoff;
use crate::model::live::fleet::host_stream::link::ended::Ended;
use crate::model::live::fleet::stream::stay::Stay;
use crate::model::live::fleet::stream::stream_control::StreamControl;
use crate::model::live::held::LinkState;
use crate::model::live::state::State;

impl HostStream {
    pub(in super::super) async fn cycle(
        &self,
        controls: &mut mpsc::UnboundedReceiver<StreamControl>,
        backoff: &mut Backoff,
    ) -> Ended {
        let mut stay = self.presence.watch();
        let ended = self.connect_once(controls, backoff).await;
        if matches!(ended, Ended::Stopped) {
            return ended;
        }
        if matches!(ended, Ended::Dropped) && stay.is_over() {
            self.wait_for_the_return(&mut stay).await;
            backoff.reset();
            return ended;
        }
        let link = ended.link();
        self.hub.edit(|state| {
            state.lose_snapshot(&self.host);
            state.link(&self.host, link);
        });
        self.rest(&ended, (backoff, stay)).await;
        ended
    }

    pub(in super::super) fn was_known(&self) -> bool {
        let link = self.hub.read(|state| {
            let mut slots = state.hosts.iter();
            let slot = slots.find(|slot| slot.spec.id == self.host);
            slot.map(|slot| slot.link)
        });
        link.is_some_and(|link| link != LinkState::Connecting)
    }

    async fn wait_for_the_return(
        &self,
        stay: &mut Stay,
    ) {
        self.hub.edit(|state| abandoned(state, &self.host));
        stay.returned().await;
    }

    async fn rest(
        &self,
        ended: &Ended,
        (backoff, mut stay): (&mut Backoff, Stay),
    ) {
        let called = self.redial.notified();
        if matches!(ended, Ended::Unpaired) {
            called.await;
            return backoff.reset();
        }
        tokio::select! {
            () = tokio::time::sleep(backoff.wait(self.now())) => {},
            () = called => backoff.reset(),
            () = stay.left_and_returned() => backoff.reset(),
        }
    }

    async fn connect_once(
        &self,
        controls: &mut mpsc::UnboundedReceiver<StreamControl>,
        backoff: &mut Backoff,
    ) -> Ended {
        match self.dial.open().await {
            Ok(connection) => self.session(connection, controls, backoff).await,
            Err(error) => self.unopened(&error),
        }
    }

    pub(in super::super) fn unopened(
        &self,
        error: &daemonapi::Error,
    ) -> Ended {
        emit(&HostStreamEvent::Unopened {
            host: &self.host,
            error,
        });
        Ended::by(error)
    }
}

fn abandoned(
    state: &mut State,
    host: &str,
) {
    if let Some(slot) = state.host_mut(host) {
        slot.store.abandon_snapshot();
    }
}

#[cfg(test)]
mod tests {
    use std::collections::VecDeque;
    use std::sync::{Arc, Mutex, OnceLock};
    use std::time::Duration;

    use daemonapi::{Connection, Dial, Opening};
    use tokio::sync::{Notify, Semaphore};

    use super::*;
    use crate::model::live::held::{Clock, HostSpec};
    use crate::model::live::state::Hub;
    use crate::model::live::{Outcome, Presence};
    use crate::test_support::rigs::stream_rig::{
        LONGEST_WAIT, Peer, READY, Rig, pair, refused_when_empty, start_dialling,
    };
    use crate::test_support::{FakeDaemon, local};

    struct Refuses(u16);

    impl Dial for Refuses {
        fn open(&self) -> Opening<'_> {
            let refusal = daemonapi::Error::Refused {
                path: "/v1/hello".into(),
                status: self.0,
                code: None,
                message: "refused".into(),
                data: Box::default(),
            };
            Box::pin(std::future::ready(Err(refusal)))
        }
    }

    fn stream(dial: Arc<dyn Dial>) -> HostStream {
        let client = daemonapi::Client::new(FakeDaemon::shared(), local());
        let spec = HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: None,
        };
        HostStream {
            hub: Hub::new(
                State::new(vec![crate::test_support::slot_on(spec, client.clone())]),
                Arc::new(|| {}),
            ),
            host: "local".into(),
            dial,
            client,
            outcome: Arc::new(|_| {}),
            footers: Arc::new(crate::footer::Footers::new(
                &tokio::runtime::Handle::current(),
                Arc::new(|_| {}),
            )),
            redial: Arc::new(Notify::new()),
            presence: Presence::default(),
            longest_wait: LONGEST_WAIT,
        }
    }

    #[tokio::main(flavor = "current_thread")]
    async fn link_after_refusal(status: u16) -> LinkState {
        let stream = stream(Arc::new(Refuses(status)));
        let (_, mut controls) = mpsc::unbounded_channel();
        let ended = stream
            .connect_once(&mut controls, &mut Backoff::up_to(LONGEST_WAIT))
            .await;
        ended.link()
    }

    const CASES: [(u16, LinkState); 3] = [
        (426, LinkState::UpdateRequired),
        (401, LinkState::Unpaired),
        (500, LinkState::Down),
    ];

    #[test]
    fn a_refusal_a_person_can_mend_ends_the_connection_as_such() {
        for (status, link) in CASES {
            assert_eq!(link_after_refusal(status), link, "{status}");
        }
    }

    struct Watched {
        hub: OnceLock<Arc<Hub>>,
        next: Mutex<VecDeque<Connection>>,
        seen: Mutex<Vec<LinkState>>,
        dialled: Semaphore,
    }

    impl Dial for Watched {
        fn open(&self) -> Opening<'_> {
            let hub = self.hub.get();
            let link = hub.map(|hub| hub.read(|state| state.hosts[0].link));
            self.seen.lock().unwrap().extend(link);
            self.dialled.add_permits(1);
            let next = self.next.lock().unwrap().pop_front();
            Box::pin(std::future::ready(refused_when_empty(next)))
        }
    }

    impl Watched {
        async fn seen_at(
            &self,
            dials: u32,
        ) -> Vec<LinkState> {
            let dialled = self.dialled.acquire_many(dials);
            drop(dialled.await.unwrap());
            self.seen()
        }

        fn seen(&self) -> Vec<LinkState> {
            self.seen.lock().unwrap().clone()
        }
    }

    fn watched(connections: impl IntoIterator<Item = Connection>) -> (Rig, Arc<Watched>) {
        let dial = Arc::new(Watched {
            hub: OnceLock::new(),
            next: Mutex::new(connections.into_iter().collect()),
            seen: Mutex::default(),
            dialled: Semaphore::new(0),
        });
        let shared: Arc<Watched> = Arc::clone(&dial);
        let rig = start_dialling(shared, FakeDaemon::shared());
        dial.hub.set(Arc::clone(&rig.hub)).ok();
        (rig, dial)
    }

    #[derive(Clone, Copy, Debug)]
    enum Cut {
        WhileAway,
        OnReturn,
    }

    async fn come_back_cut(
        cut: Cut,
        (rig, one): (&Rig, Peer),
    ) {
        rig.presence.leave();
        match cut {
            Cut::WhileAway => {
                let requests = one.requests;
                drop((one.frames, one.refusing));
                hung_up(requests).await;
            },
            Cut::OnReturn => drop(one),
        }
        rig.presence.come_back();
    }

    async fn hung_up(mut requests: mpsc::UnboundedReceiver<String>) {
        while requests.recv().await.is_some() {}
    }

    async fn seen_when_cut(cut: Cut) -> (Vec<LinkState>, Duration) {
        let (first, one) = pair();
        let (second, _two) = pair();
        let (rig, dial) = watched([first, second]);
        one.frames.send(READY.into()).await.unwrap();
        rig.until(|state| state.hosts[0].link == LinkState::Live)
            .await;
        let left = tokio::time::Instant::now();
        come_back_cut(cut, (&rig, one)).await;
        (dial.seen_at(2).await, left.elapsed())
    }

    const CUTS: [Cut; 2] = [Cut::WhileAway, Cut::OnReturn];
    const LIVE_THROUGHOUT: [LinkState; 2] = [LinkState::Connecting, LinkState::Live];

    #[tokio::test(start_paused = true)]
    async fn a_connection_the_app_ended_by_leaving_is_dialled_at_once_and_not_told_as_lost() {
        let told = futures_util::future::join_all(CUTS.map(seen_when_cut)).await;
        let quiet = (LIVE_THROUGHOUT.to_vec(), Duration::ZERO);
        assert_eq!(told, [quiet.clone(), quiet], "{CUTS:?}");
    }

    #[tokio::test(start_paused = true)]
    async fn a_host_that_was_down_is_dialled_when_the_app_comes_back() {
        let (rig, dial) = watched([]);
        dial.seen_at(4).await;
        let returned = tokio::time::Instant::now();
        rig.presence.leave();
        rig.presence.come_back();
        dial.seen_at(5).await;
        assert_eq!(returned.elapsed(), Duration::ZERO);
    }

    #[tokio::test(start_paused = true)]
    async fn a_host_that_is_off_when_the_app_comes_back_is_told_as_down() {
        let (first, one) = pair();
        let (rig, _dial) = watched([first]);
        one.frames.send(READY.into()).await.unwrap();
        rig.until(|state| state.hosts[0].link == LinkState::Live)
            .await;
        come_back_cut(Cut::OnReturn, (&rig, one)).await;
        rig.until(|state| state.hosts[0].link == LinkState::Down)
            .await;
    }
    async fn dials_after(
        dial: &Watched,
        count: usize,
    ) -> Vec<u128> {
        let lost = tokio::time::Instant::now();
        let mut waited = Vec::new();
        for _ in 0..count {
            dial.dialled.acquire().await.unwrap().forget();
            waited.push(lost.elapsed().as_millis());
        }
        waited
    }

    #[tokio::test(start_paused = true)]
    async fn a_connection_that_stood_is_dialled_at_once_and_then_ever_later() {
        let (first, one) = pair();
        let (rig, dial) = watched([first]);
        set_clock(&rig);
        dial.dialled.acquire().await.unwrap().forget();
        one.frames.send(READY.into()).await.unwrap();
        rig.until(|state| state.hosts[0].link == LinkState::Live)
            .await;
        tokio::time::sleep(Duration::from_secs(60)).await;
        drop(one);
        assert_eq!(dials_after(&dial, 5).await, [0, 250, 750, 1750, 3750]);
    }

    fn test_now() -> std::time::Instant {
        tokio::time::Instant::now().into_std()
    }

    fn set_clock(rig: &Rig) {
        rig.hub.edit(|state| state.clock = Clock::new(test_now));
    }

    struct CutOff {
        first: Mutex<Option<Connection>>,
        back_at: OnceLock<tokio::time::Instant>,
        peers: Mutex<Vec<Peer>>,
        is_back: Semaphore,
    }

    impl Dial for CutOff {
        fn open(&self) -> Opening<'_> {
            let first = self.first.lock().unwrap().take();
            let next = first.or_else(|| self.after_the_cut());
            Box::pin(std::future::ready(refused_when_empty(next)))
        }
    }

    impl CutOff {
        fn after_the_cut(&self) -> Option<Connection> {
            let back_at = self.back_at.get();
            back_at.filter(|at| **at <= tokio::time::Instant::now())?;
            self.is_back.add_permits(1);
            let (connection, peer) = pair();
            peer.frames.try_send(READY.into()).unwrap();
            self.peers.lock().unwrap().push(peer);
            Some(connection)
        }
    }

    async fn lost_for(cut: u64) -> u128 {
        let (first, one) = pair();
        let dial = Arc::new(CutOff {
            first: Mutex::new(Some(first)),
            back_at: OnceLock::new(),
            peers: Mutex::default(),
            is_back: Semaphore::new(0),
        });
        let shared: Arc<CutOff> = Arc::clone(&dial);
        let rig = start_dialling(shared, FakeDaemon::shared());
        set_clock(&rig);
        one.frames.send(READY.into()).await.unwrap();
        rig.until(|state| state.hosts[0].link == LinkState::Live)
            .await;
        tokio::time::sleep(Duration::from_secs(60)).await;
        let lost = tokio::time::Instant::now();
        dial.back_at.set(lost + Duration::from_millis(cut)).unwrap();
        drop(one);
        dial.is_back.acquire().await.unwrap().forget();
        rig.until(|state| state.hosts[0].link == LinkState::Live)
            .await;
        lost.elapsed().as_millis()
    }

    #[tokio::test(start_paused = true)]
    async fn after_a_cut_of_up_to_half_a_second_the_connection_stands_within_one() {
        let cuts = [0, 100, 300, 500, 1500].map(lost_for);
        let lost = futures_util::future::join_all(cuts).await;
        assert_eq!(lost, [0, 250, 750, 750, 1750]);
    }

    struct Fickle(Semaphore);

    impl Dial for Fickle {
        fn open(&self) -> Opening<'_> {
            self.0.add_permits(1);
            let (connection, peer) = pair();
            peer.frames.try_send(READY.into()).unwrap();
            Box::pin(std::future::ready(Ok(connection)))
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_host_that_accepts_and_drops_at_once_is_left_ever_longer_alone() {
        let dial = Arc::new(Fickle(Semaphore::new(0)));
        let _rig = start_dialling(Arc::clone(&dial) as Arc<dyn Dial>, FakeDaemon::shared());
        tokio::time::sleep(Duration::from_millis(60_500)).await;
        assert_eq!(dial.0.available_permits(), 8, "at 0, 0.25, 0.75 … 31.75 s");
    }

    async fn rested(rig: &mut Rig) -> Option<Outcome> {
        tokio::time::sleep(LONGEST_WAIT).await;
        rig.outcomes.try_recv().ok()
    }

    #[tokio::test(start_paused = true)]
    async fn a_host_is_told_as_back_every_time_but_the_first() {
        let (first, one) = pair();
        let (second, two) = pair();
        let (mut rig, _dial) = watched([first, second]);
        one.frames.send(READY.into()).await.unwrap();
        assert_eq!(rested(&mut rig).await, None, "it was never away");
        drop(one);
        two.frames.send(READY.into()).await.unwrap();
        let back = Outcome::HostBack("local".into());
        assert_eq!(rested(&mut rig).await, Some(back));
        assert_eq!(rested(&mut rig).await, None, "once");
    }
}

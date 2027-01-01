mod pairing_event;
mod state;
mod steps;
mod text;

pub use state::pairing_pending::PairingPending;
pub use state::pairing_stage::PairingStage;
pub use state::pairing_state::PairingState;
pub use text::endpoint_text::{EndpointError, normalized_endpoint};
pub use text::host_id_text::new_host_id;

use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use crate::model::live::ChangeSignal;

use crate::model::live::Fleet;
use crate::model::live::HostDesk;
use crate::store::pair::pairing::pairing_session::state::held::Held;

const CODE_SHAPE_NOTICE: &str = "A pairing code is exactly 6 digits.";

pub struct PairingSession {
    pub(crate) desk: HostDesk,
    pub(crate) fleet: Arc<Fleet>,
    signal: ChangeSignal,
    held: Mutex<Held>,
}

impl std::fmt::Debug for PairingSession {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("PairingSession")
            .finish_non_exhaustive()
    }
}

impl PairingSession {
    pub(crate) fn new(
        (fleet, desk): (Arc<Fleet>, HostDesk),
        signal: ChangeSignal,
    ) -> Arc<Self> {
        Arc::new(Self {
            desk,
            fleet,
            signal,
            held: Mutex::default(),
        })
    }

    pub(crate) fn held(&self) -> MutexGuard<'_, Held> {
        self.held.lock().unwrap_or_else(PoisonError::into_inner)
    }

    pub(crate) fn update<R>(
        &self,
        change: impl FnOnce(&mut Held) -> R,
    ) -> R {
        let result = change(&mut self.held());
        (self.signal)();
        result
    }

    pub fn state(&self) -> PairingState {
        self.held().state.clone()
    }

    pub fn edited(&self) {
        self.update(|held| {
            held.state.error = None;
            held.state.notice = None;
        });
    }

    pub fn submit_address(
        self: &Arc<Self>,
        name: &str,
        address: &str,
    ) {
        let name = name.trim().to_owned();
        if name.is_empty() || address.trim().is_empty() {
            return;
        }
        let endpoint = match normalized_endpoint(address) {
            Ok(endpoint) => endpoint,
            Err(reason) => return self.fail_with(reason.to_string()),
        };
        if !self.begin(PairingPending::Probing) {
            return;
        }
        let session = Arc::clone(self);
        self.fleet
            .handle()
            .spawn(async move { session.probe(name, endpoint).await });
    }

    fn begin(
        &self,
        pending: PairingPending,
    ) -> bool {
        self.update(|held| held.begin(pending))
    }

    fn fail_with(
        &self,
        error: String,
    ) {
        self.update(|held| held.state.error = Some(error));
    }

    pub fn confirm(self: &Arc<Self>) {
        let Some((endpoint, fingerprint)) = self.update(Held::enter_code) else {
            return;
        };
        let session = Arc::clone(self);
        self.fleet
            .handle()
            .spawn(async move { session.greet(endpoint, fingerprint).await });
    }

    pub fn back(&self) {
        self.update(Held::step_back);
    }

    pub fn submit_code(
        self: &Arc<Self>,
        code: &str,
    ) {
        let request = {
            let held = self.held();
            let ready = held.state.stage == PairingStage::Code;
            ready.then(|| held.request(code))
        };
        let Some(request) = request else {
            return;
        };
        if !Held::code_shaped(code) {
            return self.update(|held| held.state.notice = Some(CODE_SHAPE_NOTICE.to_owned()));
        }
        if !self.begin(PairingPending::Pairing) {
            return;
        }
        self.update(|held| held.state.notice = None);
        let session = Arc::clone(self);
        self.fleet
            .handle()
            .spawn(async move { session.redeem(request).await });
    }
}

#[cfg(test)]
mod tests {
    use tokio::sync::Notify;

    use super::*;
    use crate::model::live::HostBook;
    use crate::model::live::Hub;
    use crate::test_support::{CLIENT, FakeBook, PRINT, notes, state};

    struct Rig {
        session: Arc<PairingSession>,
        hub: Arc<Hub>,
        book: Arc<FakeBook>,
        fleet: Arc<Fleet>,
        changed: Arc<Notify>,
    }

    fn rig(book: FakeBook) -> Rig {
        let (state, daemon) = state();
        let transport: Arc<dyn protocol::DaemonTransport> = daemon;
        let hub = Hub::new(state, Arc::new(|| {}));
        let fleet = Fleet::new(
            &tokio::runtime::Handle::current(),
            &hub,
            crate::test_support::quiet_wiring(&transport),
        );
        let book = Arc::new(book);
        let desk = HostDesk {
            book: Arc::<FakeBook>::clone(&book) as Arc<dyn HostBook>,
            notes: Arc::new(notes()),
            extensions: Arc::new(crate::extensions::HostExtensionSet::new(Arc::clone(
                &transport,
            ))),
        };
        let changed = Arc::new(Notify::new());
        let wake = Arc::clone(&changed);
        let signal: ChangeSignal = Arc::new(move || wake.notify_one());
        let session = PairingSession::new((Arc::clone(&fleet), desk), signal);
        Rig {
            session,
            hub,
            book,
            fleet,
            changed,
        }
    }

    async fn settled(rig: &Rig) -> PairingState {
        while rig.session.state().pending != PairingPending::Idle {
            rig.changed.notified().await;
        }
        rig.session.state()
    }

    #[tokio::test]
    async fn a_host_is_paired_against_the_fingerprint_that_was_confirmed() {
        let rig = rig(FakeBook::default());
        rig.session.submit_address("Home Lab", " Lab.Local ");
        let probed = settled(&rig).await;
        assert_eq!(probed.stage, PairingStage::Fingerprint);
        assert_eq!(probed.fingerprint, PRINT);
        rig.session.submit_code("123456");
        assert_eq!(
            rig.session.state().stage,
            PairingStage::Fingerprint,
            "not confirmed yet"
        );
        rig.session.confirm();
        rig.session.submit_code("12");
        assert!(
            rig.session.state().notice.is_some(),
            "a short code is not sent"
        );
        rig.session.submit_code("123456");
        assert_eq!(settled(&rig).await.stage, PairingStage::Paired);
        let sent = rig.book.paired();
        assert_eq!(sent.len(), 1);
        assert_eq!(sent[0].endpoint, "lab.local:3737");
        assert_eq!(sent[0].fingerprint, PRINT);
        assert!(sent[0].host_id.starts_with("home-lab-"));
        assert_eq!(rig.fleet.len(), 1);
        assert_eq!(rig.hub.read(|state| state.hosts.len()), 2);
        let note = rig.session.desk.notes.get(&sent[0].host_id).unwrap();
        assert_eq!(
            (note.name.as_str(), note.client_id.as_str()),
            ("Home Lab", CLIENT)
        );
    }

    async fn probed_with(book: FakeBook) -> (Rig, PairingState) {
        let rig = rig(book);
        rig.session.submit_address("Lab", "lab.local");
        let state = settled(&rig).await;
        (rig, state)
    }

    async fn paired_with(book: FakeBook) -> (Rig, PairingState) {
        let (rig, _) = probed_with(book).await;
        rig.session.confirm();
        rig.session.submit_code("123456");
        let state = settled(&rig).await;
        (rig, state)
    }

    fn assert_refused(
        (rig, state): &(Rig, PairingState),
        words: &str,
    ) {
        let error = state.error.clone().unwrap_or_default();
        assert!(error.contains(words), "{error}");
        assert_ne!(state.stage, PairingStage::Paired);
        assert_eq!(rig.fleet.len(), 0);
    }

    async fn greeted_with(book: FakeBook) -> (Rig, PairingState) {
        let (rig, _) = probed_with(book).await;
        rig.session.confirm();
        while rig.session.state().error.is_none() {
            rig.changed.notified().await;
        }
        let state = rig.session.state();
        assert_eq!(state.stage, PairingStage::Code);
        assert_eq!(rig.book.paired().len(), 0);
        let asked = vec![("lab.local:3737".to_owned(), PRINT.to_owned())];
        assert_eq!(rig.book.greeted(), asked);
        (rig, state)
    }

    #[derive(Clone, Copy)]
    enum Failing {
        Probe,
        Greeting,
        Pairing,
    }

    type Case = (Failing, &'static str, &'static str);

    const CASES: [Case; 3] = [
        (Failing::Probe, "cannot reach lab.local:3737", "Can’t reach"),
        (
            Failing::Greeting,
            "Update Crowbar on this host",
            "Update Crowbar on this host",
        ),
        (
            Failing::Pairing,
            "the host refused pairing (401 Unauthorized): no",
            "That code didn’t work",
        ),
    ];

    async fn failed(
        step: Failing,
        text: &str,
    ) -> (Rig, PairingState) {
        match step {
            Failing::Probe => probed_with(FakeBook::failing_probe(text)).await,
            Failing::Greeting => greeted_with(FakeBook::failing_greet(text)).await,
            Failing::Pairing => paired_with(FakeBook::failing_pair(text)).await,
        }
    }

    async fn assert_each_failure() {
        for (step, text, words) in CASES {
            assert_refused(&failed(step, text).await, words);
        }
    }

    #[tokio::test]
    async fn a_failed_step_says_why_and_leaves_nothing_followed() {
        assert_each_failure().await;
    }
}

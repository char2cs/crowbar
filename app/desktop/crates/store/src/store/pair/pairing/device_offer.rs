use std::sync::{Arc, Mutex, PoisonError};

use chrono::{DateTime, Utc};
use daemonapi::Call;
use tokio::runtime::Handle;
use tokio::task::AbortHandle;

use crate::model::live::ChangeSignal;
use crate::store::pair::pairing::offer::Offer;
use crate::store::pair::pairing::offer_state::OfferState;

const CODE_PATH: &str = "/v1/pair/code";

pub struct DeviceOffer {
    client: daemonapi::Client,
    handle: Handle,
    signal: ChangeSignal,
    now: fn() -> DateTime<Utc>,
    state: Mutex<OfferState>,
    minting: Mutex<Option<AbortHandle>>,
}

impl std::fmt::Debug for DeviceOffer {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("DeviceOffer")
            .finish_non_exhaustive()
    }
}

impl DeviceOffer {
    pub(crate) fn start(
        client: daemonapi::Client,
        handle: Handle,
        signal: ChangeSignal,
        now: fn() -> DateTime<Utc>,
    ) -> Arc<Self> {
        let offer = Arc::new(Self {
            client,
            handle,
            signal,
            now,
            state: Mutex::new(OfferState::Minting),
            minting: Mutex::new(None),
        });
        offer.renew();
        offer
    }

    pub fn state(&self) -> OfferState {
        self.state
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .clone()
    }

    pub fn renew(self: &Arc<Self>) {
        let mut minting = self.minting.lock().unwrap_or_else(PoisonError::into_inner);
        if let Some(previous) = minting.take() {
            previous.abort();
        }
        self.settle(OfferState::Minting);
        let offer = Arc::clone(self);
        let task = self.handle.spawn(async move { offer.mint().await });
        *minting = Some(task.abort_handle());
    }

    async fn mint(&self) {
        match self.client.fetch::<Offer>(Call::post(CODE_PATH)).await {
            Ok(minted) => self.show_until_it_runs_out(minted).await,
            Err(error) => self.fail(&error),
        }
    }

    async fn show_until_it_runs_out(
        &self,
        minted: Offer,
    ) {
        let lasts = minted.lasts((self.now)());
        self.settle(OfferState::Ready(minted.shown()));
        if let Some(lasts) = lasts {
            tokio::time::sleep(lasts).await;
            self.settle(OfferState::Lapsed);
        }
    }

    fn fail(
        &self,
        error: &daemonapi::Error,
    ) {
        tracing::warn!(%error, "no pairing code could be made");
        self.settle(OfferState::Failed);
    }

    fn settle(
        &self,
        next: OfferState,
    ) {
        *self.state.lock().unwrap_or_else(PoisonError::into_inner) = next;
        (self.signal)();
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use tokio::sync::Notify;

    use super::*;
    use crate::store::pair::pairing::local_dates;
    use crate::test_support::{FakeDaemon, local};

    const MINTED: &str = r#"{"code":"123456","serverFingerprint":"SHA256:ab","addresses":["192.168.1.4:3737"],"expiresAt":"2026-11-26T01:15:00Z"}"#;

    fn five_minutes_before() -> DateTime<Utc> {
        "2026-11-26T01:10:00Z".parse().unwrap_or_default()
    }

    fn offer_on(daemon: &Arc<FakeDaemon>) -> (Arc<DeviceOffer>, Arc<Notify>) {
        let client = daemonapi::Client::new(Arc::<FakeDaemon>::clone(daemon), local());
        let changed = Arc::new(Notify::new());
        let notify = Arc::clone(&changed);
        let signal: ChangeSignal = Arc::new(move || notify.notify_one());
        (
            DeviceOffer::start(client, Handle::current(), signal, five_minutes_before),
            changed,
        )
    }

    async fn settled(
        offer: &DeviceOffer,
        changed: &Notify,
    ) -> OfferState {
        while offer.state() == OfferState::Minting {
            changed.notified().await;
        }
        offer.state()
    }

    #[tokio::test]
    async fn a_minted_code_is_grouped_with_where_to_reach_this_computer() {
        let daemon = FakeDaemon::shared();
        daemon.ok("POST", CODE_PATH, MINTED);
        let (offer, changed) = offer_on(&daemon);
        let expected = Offer {
            code: "123 456".to_owned(),
            until: local_dates::time("2026-11-26T01:15:00Z").unwrap_or_default(),
            addresses: vec!["192.168.1.4:3737".to_owned()],
            fingerprint: "SHA256:ab".to_owned(),
            link: String::new(),
            picture: Vec::new(),
        };
        assert_eq!(settled(&offer, &changed).await, OfferState::Ready(expected));
    }

    #[tokio::test]
    async fn a_refused_mint_fails_and_a_new_code_asks_again() {
        let daemon = FakeDaemon::shared();
        daemon.answer(
            ("POST", CODE_PATH),
            409,
            r#"{"success":false,"error":"off"}"#,
        );
        let (offer, changed) = offer_on(&daemon);
        assert_eq!(settled(&offer, &changed).await, OfferState::Failed);
        daemon.ok("POST", CODE_PATH, MINTED);
        offer.renew();
        assert!(matches!(
            settled(&offer, &changed).await,
            OfferState::Ready(_)
        ));
        let mints = daemon
            .seen()
            .iter()
            .filter(|seen| seen.path == CODE_PATH)
            .count();
        assert_eq!(mints, 2);
    }

    const CASES: [(u64, bool); 2] = [(299, false), (301, true)];

    async fn minted() -> (Arc<DeviceOffer>, Arc<Notify>) {
        let daemon = FakeDaemon::shared();
        daemon.ok("POST", CODE_PATH, MINTED);
        let (offer, changed) = offer_on(&daemon);
        settled(&offer, &changed).await;
        (offer, changed)
    }

    async fn pass(seconds: u64) {
        tokio::time::advance(Duration::from_secs(seconds)).await;
        tokio::task::yield_now().await;
    }

    async fn lapsed_after(seconds: u64) -> bool {
        let (offer, _changed) = minted().await;
        pass(seconds).await;
        offer.state() == OfferState::Lapsed
    }

    async fn each_wait_ends_as_its_case_says() {
        for (waited, lapsed) in CASES {
            assert_eq!(lapsed_after(waited).await, lapsed, "{waited}s");
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_code_runs_out_at_its_expiry() {
        each_wait_ends_as_its_case_says().await;
    }

    #[tokio::test(start_paused = true)]
    async fn a_newer_code_is_not_cut_short_by_the_one_before_it() {
        let (offer, changed) = minted().await;
        pass(240).await;
        offer.renew();
        settled(&offer, &changed).await;
        pass(240).await;
        assert!(matches!(offer.state(), OfferState::Ready(_)));
    }
}

use std::sync::Arc;
use std::time::Duration;

use http::{HeaderValue, Request};
use protocol::HostId;
use tokio::task::JoinSet;

use crate::error::Error;
use crate::host::hosts::{Endpoint, HostRegistry};
use crate::proxy::journal_sink::emit;
use crate::transport::remote::dial::{Dialled, PairedHost, Reached, dial_any};
use crate::transport::remote::link::{Attempt, Era, EraStream, HostLinks, until_one_era};
use crate::transport::remote::remote_event::RemoteEvent;
use crate::transport::remote::secrets::TokenStore;

pub(crate) const REMOTE_BODY_LIMIT: usize = 256 * 1024 * 1024;

const CALL_TIMEOUT: Duration = Duration::from_secs(10);
const CALL_PATH: &str = "/v1/health";

pub(crate) struct RemoteHosts {
    registry: Arc<HostRegistry>,
    tokens: Arc<dyn TokenStore>,
    era: Era,
    links: Arc<HostLinks>,
}

impl RemoteHosts {
    pub(crate) fn new(
        registry: Arc<HostRegistry>,
        tokens: Arc<dyn TokenStore>,
    ) -> Self {
        Self {
            registry,
            tokens,
            era: Era::default(),
            links: Arc::default(),
        }
    }

    pub(crate) fn registry(&self) -> &Arc<HostRegistry> {
        &self.registry
    }

    pub(crate) fn tokens(&self) -> &Arc<dyn TokenStore> {
        &self.tokens
    }

    pub(crate) fn links(&self) -> &HostLinks {
        &self.links
    }

    pub(crate) async fn reach(
        &self,
        host: &HostId,
    ) -> Result<Reached, Error> {
        until_one_era(|| self.reach_once(host)).await
    }

    pub(crate) async fn resume(self: &Arc<Self>) {
        self.era.renew();
        let calls: JoinSet<()> = self
            .registry
            .list()
            .into_iter()
            .map(|(host, _)| Arc::clone(self).call(host))
            .collect();
        calls.join_all().await;
    }

    async fn call(
        self: Arc<Self>,
        host: HostId,
    ) {
        self.links.called_again(&host);
        let attempt = self.attempt(&host);
        let mut request = Request::new(Vec::new());
        *request.uri_mut() = http::Uri::from_static(CALL_PATH);
        let called = tokio::time::timeout(CALL_TIMEOUT, self.forward(&host, request)).await;
        if called.is_err() {
            attempt.failed(&Error::UpgradeTimeout);
        }
    }

    fn attempt(
        &self,
        host: &HostId,
    ) -> Attempt {
        Attempt::start(Arc::clone(&self.links), host.clone(), self.era.current())
    }

    async fn reach_once(
        &self,
        host: &HostId,
    ) -> Option<Result<Reached, Error>> {
        let attempt = self.attempt(host);
        let dialling = self.dial_paired(host);
        let dialled = attempt.era().run_until_cancelled(dialling).await?;
        Some(
            dialled
                .inspect_err(|error| attempt.failed(error))
                .map(|(dialled, authorization)| Reached {
                    stream: Box::new(EraStream::new(dialled.tls, attempt.era().clone())),
                    authorization,
                    attempt,
                }),
        )
    }

    async fn dial_paired(
        &self,
        host: &HostId,
    ) -> Result<(Dialled, HeaderValue), Error> {
        let paired = PairedHost::load(&self.registry, &self.tokens, host).await?;
        let dialled = dial_any(paired.hosts).await?;
        self.keep_first(host, &dialled.endpoint).await;
        Ok((dialled, paired.authorization))
    }

    async fn keep_first(
        &self,
        host: &HostId,
        answered: &Endpoint,
    ) {
        if self.registry.get(host).as_ref() == Some(answered) {
            return;
        }
        if let Err(error) = self
            .registry
            .put_first(host.clone(), answered.clone())
            .await
        {
            emit(&RemoteEvent::AddressNotKept { error: &error });
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::transport::remote::link::{HostEvent, HostLink};
    use crate::transport::remote::secrets::MemoryTokenStore;

    #[tokio::test]
    async fn a_host_whose_key_is_gone_is_told_as_refused_when_the_app_comes_back() {
        let registry = Arc::new(HostRegistry::in_memory());
        let host = HostId::new("host-1").unwrap();
        registry
            .insert(host.clone(), Endpoint::parse("10.0.0.2:7000").unwrap())
            .await
            .unwrap();
        let hosts = Arc::new(RemoteHosts::new(
            registry,
            Arc::new(MemoryTokenStore::default()),
        ));
        let mut events = hosts.links().follow();
        hosts.resume().await;
        let told: Vec<HostEvent> = std::iter::from_fn(|| events.try_recv().ok()).collect();
        let event = |link| HostEvent {
            host: host.clone(),
            link,
        };
        assert_eq!(
            told,
            [event(HostLink::Reconnecting), event(HostLink::KeyRefused)]
        );
    }
}

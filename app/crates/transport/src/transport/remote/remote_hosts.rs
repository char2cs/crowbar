use std::future::Future;
use std::sync::Arc;
use std::time::Duration;

use http::{HeaderValue, Request};
use protocol::HostId;
use tokio::task::JoinSet;
use tokio::time::error::Elapsed;

use crate::error::Error;
use crate::host::hosts::HostRegistry;
use crate::transport::remote::dial::{Dialled, PairedHost, Reached, keep_first, race};
use crate::transport::remote::link::{Attempt, Era, EraStream, HostLinks, until_one_era};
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
            links: Arc::new(HostLinks::new(Arc::clone(&registry))),
            registry,
            tokens,
            era: Era::default(),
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

    pub(crate) fn resume(self: &Arc<Self>) -> impl Future<Output = ()> + Send + 'static {
        self.era.renew();
        let calls: JoinSet<()> = self
            .registry
            .list()
            .into_iter()
            .map(|(host, _)| Arc::clone(self).call(host))
            .collect();
        async move {
            calls.join_all().await;
        }
    }

    async fn call(
        self: Arc<Self>,
        host: HostId,
    ) {
        self.links.called_again(&host);
        let mut request = Request::new(Vec::new());
        *request.uri_mut() = http::Uri::from_static(CALL_PATH);
        let call = self.forward(&host, request);
        if let Err(elapsed) = self.within(&host, CALL_TIMEOUT, call).await {
            tracing::debug!("a host was called and did not answer: {elapsed}");
        }
    }

    pub(crate) async fn within<T>(
        &self,
        host: &HostId,
        limit: Duration,
        answer: impl Future<Output = T>,
    ) -> Result<T, Elapsed> {
        let attempt = self.attempt(host);
        tokio::time::timeout(limit, answer)
            .await
            .inspect_err(|_| attempt.failed(&Error::UpgradeTimeout))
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
        let (dialled, slower) = race(paired.hosts).await?;
        let place = (host.clone(), dialled.endpoint.clone());
        tokio::spawn(keep_first(Arc::clone(&self.registry), place, slower));
        Ok((dialled, paired.authorization))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::hosts::Endpoint;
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

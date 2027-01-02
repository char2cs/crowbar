use std::collections::HashMap;
use std::future::Future;
use std::sync::{Arc, Mutex, PoisonError};
use std::time::Duration;

use http::{HeaderValue, Request};
use protocol::HostId;
use tokio::task::JoinSet;
use tokio::time::timeout;

use crate::error::Error;
use crate::host::hosts::HostRegistry;
use crate::transport::remote::dial::{Dialled, PairedHost, Reached, keep_first, race};
use crate::transport::remote::link::{Era, EraStream, Heard, HeardStream, until_one_era};
use crate::transport::remote::secrets::TokenStore;

pub(crate) const REMOTE_BODY_LIMIT: usize = 256 * 1024 * 1024;

const CALL_TIMEOUT: Duration = Duration::from_secs(10);
const CALL_PATH: &str = "/v1/health";

pub(crate) struct RemoteHosts {
    registry: Arc<HostRegistry>,
    tokens: Arc<dyn TokenStore>,
    era: Era,
    heard: Mutex<HashMap<HostId, Heard>>,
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
            heard: Mutex::default(),
        }
    }

    pub(crate) fn heard(
        &self,
        host: &HostId,
    ) -> Heard {
        let mut heard = self.heard.lock().unwrap_or_else(PoisonError::into_inner);
        heard.entry(host.clone()).or_default().clone()
    }

    pub(crate) fn registry(&self) -> &Arc<HostRegistry> {
        &self.registry
    }

    pub(crate) fn tokens(&self) -> &Arc<dyn TokenStore> {
        &self.tokens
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
        let mut request = Request::new(Vec::new());
        *request.uri_mut() = http::Uri::from_static(CALL_PATH);
        let call = self.forward(&host, request);
        if let Err(elapsed) = timeout(CALL_TIMEOUT, call).await {
            tracing::debug!("a host was called and did not answer: {elapsed}");
        }
    }

    async fn reach_once(
        &self,
        host: &HostId,
    ) -> Option<Result<Reached, Error>> {
        let era = self.era.current();
        let dialling = self.dial_paired(host);
        let dialled = era.run_until_cancelled(dialling).await?;
        Some(dialled.map(|(dialled, authorization)| Reached {
            stream: Box::new(EraStream::new(
                HeardStream::new(dialled.tls, self.heard(host)),
                era.clone(),
            )),
            authorization,
            era,
        }))
    }

    async fn dial_paired(
        &self,
        host: &HostId,
    ) -> Result<(Dialled, HeaderValue), Error> {
        let paired = PairedHost::load(&self.registry, &self.tokens, host).await?;
        let (dialled, slower) = race(paired.hosts, &self.heard(host)).await?;
        let place = (host.clone(), dialled.endpoint.clone());
        tokio::spawn(keep_first(Arc::clone(&self.registry), place, slower));
        Ok((dialled, paired.authorization))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::hosts::Endpoint;
    use crate::transport::remote::secrets::MemoryTokenStore;

    #[tokio::test]
    async fn coming_back_gives_up_what_was_opened_before_and_asks_for_the_key_anew() {
        let registry = Arc::new(HostRegistry::in_memory());
        let host = HostId::new("host-1").unwrap();
        let endpoint = Endpoint::parse("10.0.0.2:7000").unwrap();
        registry.insert(host.clone(), endpoint).await.unwrap();
        let tokens = Arc::new(MemoryTokenStore::default());
        let hosts = Arc::new(RemoteHosts::new(registry, tokens));
        let before = hosts.era.current();
        hosts.resume().await;
        assert!(before.is_cancelled());
        let reached = hosts.reach(&host).await;
        assert!(matches!(reached, Err(Error::NoCredential)));
    }
}

pub(crate) mod access_scope;
mod channel;
mod local;
pub(crate) mod remote;
mod removal_event;
mod routing;
mod shell;

pub use access_scope::EXTENSION_HEADER;
pub(crate) use channel::http_conn::{Channel, open_channel, send};
pub use channel::websocket::TextStream;
pub(crate) use channel::websocket::{OpenedStream, UpstreamRequest, UpstreamSocket, ws_config};
pub use local::{SocketLocator, local_get};
#[cfg(feature = "os-keychain")]
pub use remote::OsKeychain;
pub use remote::{
    CachedTokenStore, HostEvent, HostLink, Keychain, MemoryTokenStore, ReadError, TokenStore,
    fingerprint_of,
};
pub(crate) use remote::{
    CertificateDigest, Credential, DIGEST_BYTES, Host, Pin, REMOTE_BODY_LIMIT, RemoteHosts,
    SERVER_NAME, UnpinnedProbeVerifier, bearer, certificate_digest, client_config_with, dial_any,
    digest_of_hex, display_fingerprint,
};
pub use shell::{ShellTransport, StreamAccess};

use std::sync::Arc;
use std::time::Duration;

use protocol::HostId;
use tokio::sync::broadcast;

use crate::error::Error;
use crate::host::hosts::HostRegistry;
use crate::transport::local::LocalDaemon;
use crate::transport::remote::secrets::credential_io;
use crate::transport::removal_event::RemovalEvent;

pub(crate) const PROXY_TIMEOUT: Duration = Duration::from_secs(300);
const REMOVAL_BACKLOG: usize = 16;

pub struct Transport {
    local: LocalDaemon,
    remote: Arc<RemoteHosts>,
    removed: broadcast::Sender<HostId>,
}

impl std::fmt::Debug for Transport {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("Transport")
            .field("registry", self.registry())
            .finish_non_exhaustive()
    }
}

impl Transport {
    pub fn new(
        locator: Arc<dyn SocketLocator>,
        registry: Arc<HostRegistry>,
        tokens: Arc<dyn TokenStore>,
    ) -> Self {
        Self::beside(LocalDaemon::Located(locator), registry, tokens)
    }

    #[must_use]
    pub fn remote_only(
        registry: Arc<HostRegistry>,
        tokens: Arc<dyn TokenStore>,
    ) -> Self {
        Self::beside(LocalDaemon::Absent, registry, tokens)
    }

    fn beside(
        local: LocalDaemon,
        registry: Arc<HostRegistry>,
        tokens: Arc<dyn TokenStore>,
    ) -> Self {
        let (removed, _) = broadcast::channel(REMOVAL_BACKLOG);
        Self {
            local,
            remote: Arc::new(RemoteHosts::new(registry, tokens)),
            removed,
        }
    }

    #[must_use]
    pub fn registry(&self) -> &Arc<HostRegistry> {
        self.remote.registry()
    }

    #[must_use]
    pub fn tokens(&self) -> &Arc<dyn TokenStore> {
        self.remote.tokens()
    }

    pub async fn remove_host(
        &self,
        host_id: &HostId,
    ) -> Result<(), Error> {
        self.registry().remove(host_id.clone()).await?;
        if self.removed.send(host_id.clone()).is_err() {
            crate::proxy::journal_sink::emit(&RemovalEvent::Unfollowed);
        }
        self.remote.links().forget(host_id);
        credential_io::forget(self.tokens(), host_id)
            .await
            .map_err(|source| Error::CredentialRemains {
                host: host_id.clone(),
                source: Box::new(source),
            })
    }

    #[must_use]
    pub fn host_events(&self) -> broadcast::Receiver<HostEvent> {
        self.remote.links().follow()
    }

    #[must_use]
    pub fn host_link(
        &self,
        host_id: &HostId,
    ) -> Option<HostLink> {
        self.remote.links().standing(host_id).link
    }

    pub fn resume(&self) -> impl Future<Output = ()> + Send + 'static {
        self.remote.resume()
    }

    pub(crate) fn removed_hosts(&self) -> broadcast::Receiver<HostId> {
        self.removed.subscribe()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::transport::remote::MemoryTokenStore;

    #[tokio::test]
    async fn removing_a_host_is_announced_to_stream_holders_and_forgets_its_credential() {
        let tokens = Arc::new(MemoryTokenStore::default());
        tokens.set("host-1", "entry").unwrap();
        let transport = Transport::new(
            Arc::new(std::path::PathBuf::from("/nonexistent/cb-none.sock")),
            Arc::new(HostRegistry::in_memory()),
            Arc::clone(&tokens) as Arc<dyn TokenStore>,
        );
        let mut removed = transport.removed_hosts();
        let id = HostId::new("host-1").unwrap();
        transport.remove_host(&id).await.unwrap();
        assert_eq!(removed.recv().await.unwrap(), id);
        assert_eq!(
            tokens.load_entry("host-1").unwrap(),
            None,
            "the keychain entry is deleted"
        );
    }

    struct StuckStore;

    impl TokenStore for StuckStore {
        fn load_entry(
            &self,
            _: &str,
        ) -> Result<Option<String>, Error> {
            Ok(None)
        }

        fn set(
            &self,
            _: &str,
            _: &str,
        ) -> Result<(), Error> {
            Ok(())
        }

        fn delete(
            &self,
            _: &str,
        ) -> Result<(), Error> {
            Err(Error::Store("keychain locked".into()))
        }
    }

    #[tokio::test]
    async fn a_credential_that_cannot_be_deleted_is_reported_but_the_host_is_already_unreachable() {
        let registry = Arc::new(HostRegistry::in_memory());
        let id = HostId::new("host-1").unwrap();
        registry
            .insert(
                id.clone(),
                crate::host::hosts::Endpoint::parse("10.0.0.2:1").unwrap(),
            )
            .await
            .unwrap();
        let transport = Transport::new(
            Arc::new(std::path::PathBuf::from("/nonexistent/cb-none.sock")),
            Arc::clone(&registry),
            Arc::new(StuckStore),
        );
        let mut removed = transport.removed_hosts();
        let error = transport.remove_host(&id).await.unwrap_err();
        assert!(matches!(error, Error::CredentialRemains { .. }), "{error}");
        assert!(registry.get(&id).is_none(), "the host is gone");
        assert_eq!(
            removed.recv().await.unwrap(),
            id,
            "and its streams were told to end"
        );
    }
}

mod accept;
mod connections;
mod grants;
mod relay_config;
mod session;
mod state;

pub use accept::acceptor::Acceptor;
pub use accept::subprotocol::{
    IDLE_SUBPROTOCOL_PREFIX, RELAY_SUBPROTOCOL, TOKEN_SUBPROTOCOL_PREFIX,
};
pub use grants::{ExactOrigins, OriginPolicy};
pub use relay_config::RelayConfig;

use std::net::{Ipv4Addr, SocketAddr};
use std::sync::{Arc, Mutex};

use protocol::{HostId, PaneId, RelayEndpoint, RelayScope};
use tokio::sync::broadcast::{self, error::RecvError};
use tokio::sync::{Mutex as AsyncMutex, watch};
use tokio_util::sync::CancellationToken;

use crate::error::Error;
use crate::relay::accept::listening::{Listening, bind_any, bind_near};
use crate::relay::connections::book::Book;
use crate::relay::grants::token_book::TokenBook;
use crate::relay::state::State;
use crate::relay::state::adapters::tokio_clock::tokio_now;
use crate::transport::StreamAccess;
use crate::transport::Transport;

pub struct Relay {
    state: Arc<State>,
    listening: AsyncMutex<Listening>,
}

impl Relay {
    pub async fn start(
        transport: Arc<Transport>,
        policy: Arc<dyn OriginPolicy>,
        config: RelayConfig,
    ) -> Result<Self, Error> {
        let listener = bind_any().await.map_err(Error::Bind)?;
        Self::start_on(listener, transport, policy, config)
    }

    pub fn start_on(
        acceptor: impl Acceptor,
        transport: Arc<Transport>,
        policy: Arc<dyn OriginPolicy>,
        config: RelayConfig,
    ) -> Result<Self, Error> {
        let port = acceptor.local_port().map_err(Error::Bind)?;
        let removals = transport.removed_hosts();
        let state = Arc::new(State {
            connections: Book::new(config.max_connections, config.max_per_pane),
            tokens: Mutex::new(TokenBook::new(config.token_ttl)),
            shutdown: CancellationToken::new(),
            clock: Arc::new(tokio_now),
            transport,
            config,
            policy,
            port: watch::Sender::new(port),
        });
        tokio::spawn(follow_removals(Arc::clone(&state), removals));
        Ok(Self {
            listening: AsyncMutex::new(Listening::start(acceptor, &state)),
            state,
        })
    }

    pub async fn serve(
        transport: Arc<Transport>,
        origin: &str,
    ) -> Result<Self, Error> {
        let policy = ExactOrigins::new(vec![origin.to_owned()], origin);
        Self::start(transport, Arc::new(policy), RelayConfig::default()).await
    }

    #[must_use]
    pub fn addr(&self) -> SocketAddr {
        SocketAddr::from((Ipv4Addr::LOCALHOST, self.state.port()))
    }

    pub async fn reopen(&self) -> Result<SocketAddr, Error> {
        let mut listening = self.listening.lock().await;
        listening.close().await;
        let listener = bind_near(self.state.port()).await.map_err(Error::Bind)?;
        self.state
            .move_to(listener.local_port().map_err(Error::Bind)?);
        *listening = Listening::start(listener, &self.state);
        Ok(self.addr())
    }

    #[must_use]
    pub fn port_changes(&self) -> watch::Receiver<u16> {
        self.state.port.subscribe()
    }

    pub fn shutdown(&self) {
        self.state.shutdown.cancel();
    }
}

impl std::fmt::Debug for Relay {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("Relay")
            .field("addr", &self.addr())
            .finish_non_exhaustive()
    }
}

impl Drop for Relay {
    fn drop(&mut self) {
        self.state.shutdown.cancel();
    }
}

impl StreamAccess for Relay {
    fn issue(
        &self,
        scope: &RelayScope,
    ) -> Result<RelayEndpoint, Error> {
        let token = self
            .state
            .tokens()
            .issue(scope.clone(), (self.state.clock)())?;
        Ok(RelayEndpoint::new(
            format!("ws://127.0.0.1:{}", self.state.port()),
            token,
        ))
    }

    fn revoke_pane(
        &self,
        pane: &PaneId,
    ) {
        self.state.revoke_pane(pane);
    }
}

async fn follow_removals(
    state: Arc<State>,
    mut removed: broadcast::Receiver<HostId>,
) {
    while let Some(host) = state.shutdown.run_until_cancelled(removed.recv()).await {
        match host {
            Ok(host) => state.revoke_host(&host),
            Err(RecvError::Lagged(_)) => state.revoke_unregistered_hosts(),
            Err(RecvError::Closed) => return,
        }
    }
}

#[cfg(test)]
mod tests {
    use std::io;
    use std::time::Duration;

    use protocol::{HostId, PaneId, PaneOrigin};
    use tokio::sync::broadcast;

    use super::*;
    use crate::host::hosts::HostRegistry;
    use crate::relay::grants::ExactOrigins;
    use crate::transport::MemoryTokenStore;

    fn transport() -> Arc<Transport> {
        Arc::new(Transport::new(
            Arc::new(std::path::PathBuf::from("/nonexistent/cb-relay-unit.sock")),
            Arc::new(HostRegistry::in_memory()),
            Arc::new(MemoryTokenStore::default()),
        ))
    }

    const PORT: u16 = 4242;

    struct Idle {
        port: u16,
        incoming: tokio::sync::mpsc::Receiver<tokio::io::DuplexStream>,
        _dialer: tokio::sync::mpsc::Sender<tokio::io::DuplexStream>,
    }

    fn idle(port: u16) -> Idle {
        let (dialer, incoming) = tokio::sync::mpsc::channel(1);
        Idle {
            port,
            incoming,
            _dialer: dialer,
        }
    }

    impl Acceptor for Idle {
        type Stream = tokio::io::DuplexStream;

        fn local_port(&self) -> io::Result<u16> {
            Ok(self.port)
        }

        async fn accept(&mut self) -> io::Result<Self::Stream> {
            self.incoming
                .recv()
                .await
                .ok_or_else(|| io::Error::from(io::ErrorKind::BrokenPipe))
        }
    }

    fn relay_over(transport: Arc<Transport>) -> Relay {
        let policy = Arc::new(ExactOrigins::new(vec![], "crowbar-ext://{extension}"));
        Relay::start_on(idle(PORT), transport, policy, RelayConfig::default()).unwrap()
    }

    fn relay() -> Relay {
        relay_over(transport())
    }

    fn scope_on(
        host: &str,
        origin: PaneOrigin,
    ) -> RelayScope {
        RelayScope::new(
            HostId::new(host).unwrap(),
            PaneId::new("p1").unwrap(),
            origin,
        )
    }

    fn scope(origin: PaneOrigin) -> RelayScope {
        scope_on("local", origin)
    }

    #[tokio::test]
    async fn removing_a_host_cancels_its_open_streams_and_leaves_others_alone() {
        let transport = transport();
        let relay = relay_over(Arc::clone(&transport));
        let remote = scope_on("host-1", PaneOrigin::Core);
        let other = scope(PaneOrigin::Core);
        let connections = &relay.state.connections;
        let doomed_guard = connections
            .register(&remote, &relay.state.shutdown)
            .unwrap();
        let kept_guard = connections.register(&other, &relay.state.shutdown).unwrap();
        let (doomed, kept) = (doomed_guard.cancelled(), kept_guard.cancelled());
        transport.remove_host(remote.host()).await.unwrap();
        tokio::time::timeout(Duration::from_secs(30), doomed.cancelled())
            .await
            .unwrap();
        assert!(!kept.is_cancelled());
    }

    fn overflow(sender: &broadcast::Sender<HostId>) {
        for n in 0..6 {
            sender
                .send(HostId::new(format!("other-{n}")).unwrap())
                .unwrap();
        }
    }

    #[tokio::test]
    async fn a_follower_that_fell_behind_revokes_every_host_the_registry_no_longer_lists() {
        let relay = relay();
        let state = Arc::clone(&relay.state);
        let gone = scope_on("host-9", PaneOrigin::Core);
        let guard = state.connections.register(&gone, &state.shutdown).unwrap();
        let token = relay.issue(&gone).unwrap();
        let (sender, receiver) = broadcast::channel(2);
        overflow(&sender);
        let follower = tokio::spawn(follow_removals(Arc::clone(&state), receiver));
        tokio::time::timeout(Duration::from_secs(30), guard.cancelled().cancelled())
            .await
            .unwrap();
        assert!(
            state.admit_stream(token.token(), |_| Ok(())).is_err(),
            "its token is gone too"
        );
        state.shutdown.cancel();
        follower.await.unwrap();
    }
}

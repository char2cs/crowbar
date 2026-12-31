use std::path::Path;
use std::sync::Arc;

use daemonapi::CORE_ORIGIN;
use gradient::SpaceTheme;
use protocol::DaemonTransport;
use sidebar::Sink;
use store::{Follower, HostDesk, Ports, SettingsAdapter, Store, StoredTheme, SystemFonts};
use tokio::runtime::{Handle, Runtime};
use transport::{HostRegistry, Relay, ShellTransport, TokenStore, Transport};

use crate::phone::link::error::Result;
use crate::phone::link::inbox::Inbox;
use crate::phone::shown::hosts::Hosts;
use crate::phone::shown::places::Places;

const SETTINGS_FILE: &str = "settings.json";
const THREADS: usize = 2;

pub struct Connection {
    store: Store,
    settings: SettingsAdapter,
    transport: Arc<Transport>,
    relay: Arc<Relay>,
    runtime: Runtime,
}

impl std::fmt::Debug for Connection {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Connection")
            .field("store", &self.store)
            .finish_non_exhaustive()
    }
}

impl Connection {
    pub fn start(
        directory: &Path,
        (registry, tokens): (&Arc<HostRegistry>, &Arc<dyn TokenStore>),
        inbox: &Inbox,
    ) -> Result<Self> {
        let runtime = tokio::runtime::Builder::new_multi_thread()
            .worker_threads(THREADS)
            .enable_all()
            .build()?;
        let transport = Transport::remote_only(Arc::clone(registry), Arc::clone(tokens));
        let transport = Arc::new(transport);
        let entered = runtime.enter();
        let relay = Arc::new(Relay::serve(Arc::clone(&transport), CORE_ORIGIN)?);
        drop(entered);
        let daemons = daemons(runtime.handle(), &transport, &relay);
        let desk = HostDesk::open(directory, (registry, Arc::clone(tokens)), &daemons)?;
        let hosts = desk.paired(registry);
        let ports = Ports {
            desk,
            signal: inbox.signal(),
            outcome: inbox.sink(),
        };
        let store = Store::start(runtime.handle(), &daemons, hosts, ports);
        let file = directory.join(SETTINGS_FILE);
        let settings = store.settings(file, inbox.signal(), SystemFonts::default())?;
        Ok(Self {
            store,
            settings,
            transport,
            relay,
            runtime,
        })
    }

    pub fn places(&self) -> impl Places + 'static {
        self.store.view(Follower::MAIN)
    }

    pub fn commands(&self) -> impl Sink + 'static {
        self.store.commands(Follower::MAIN)
    }
}

impl Hosts for Connection {
    fn theme(
        &self,
        space: Option<&str>,
    ) -> SpaceTheme {
        let stored = store::stored_theme(&self.settings, space);
        stored.map_or_default(|stored| StoredTheme::read(&stored))
    }

    fn come_back(&self) {
        let (transport, relay) = (Arc::clone(&self.transport), Arc::clone(&self.relay));
        self.runtime.spawn(reopen(relay));
        self.runtime.spawn(async move { transport.resume().await });
    }
}

async fn reopen(relay: Arc<Relay>) {
    let reopened = relay.reopen().await;
    reopened.map_or_else(|error| tell_of_shut_streams(&error), |_| ());
}

fn tell_of_shut_streams(error: &transport::Error) {
    tracing::error!(%error, "the streams of the pages stay shut");
}

fn daemons(
    runtime: &Handle,
    transport: &Arc<Transport>,
    relay: &Arc<Relay>,
) -> Arc<dyn DaemonTransport> {
    let (runtime, transport) = (runtime.clone(), Arc::clone(transport));
    Arc::new(ShellTransport::new(
        runtime,
        transport,
        Arc::clone(relay) as _,
    ))
}

#[cfg(test)]
mod tests {
    use std::io;
    use std::net::{Ipv4Addr, TcpListener};
    use std::time::Duration;

    use protocol::HostId;
    use sidebar::HostChoice as _;
    use tokio::io::Empty;
    use transport::{Acceptor, Endpoint, ExactOrigins, MemoryTokenStore, RelayConfig};

    use super::*;

    const HOME: &str = "/nonexistent-crowbar-home";

    fn paired(ids: &[&str]) -> Arc<HostRegistry> {
        let registry = Arc::new(HostRegistry::in_memory());
        let runtime = tokio::runtime::Builder::new_current_thread().build();
        let runtime = runtime.unwrap();
        for id in ids.iter().map(|id| HostId::new(*id).unwrap()) {
            let endpoint = Endpoint::parse("192.0.2.1:9").unwrap();
            runtime.block_on(registry.insert(id, endpoint)).unwrap();
        }
        registry
    }

    struct Taken(u16);

    impl Acceptor for Taken {
        type Stream = Empty;

        fn local_port(&self) -> io::Result<u16> {
            Ok(self.0)
        }

        async fn accept(&mut self) -> io::Result<Self::Stream> {
            std::future::pending().await
        }
    }

    fn listener() -> (TcpListener, u16) {
        let listener = TcpListener::bind((Ipv4Addr::LOCALHOST, 0)).unwrap();
        let port = listener.local_addr().unwrap().port();
        (listener, port)
    }

    fn with_a_silent_host(port: u16) -> Connection {
        let registry = paired(&[]);
        let tokens = MemoryTokenStore::default();
        let pin = "00".repeat(32);
        let credential = format!(r#"{{"token":"t","pin":"{pin}"}}"#);
        tokens.set("off", &credential).unwrap();
        let tokens: Arc<dyn TokenStore> = Arc::new(tokens);
        let ends = (&registry, &tokens);
        let started = Connection::start(Path::new(HOME), ends, &Inbox::default()).unwrap();
        let endpoint = Endpoint::parse(&format!("127.0.0.1:{port}")).unwrap();
        let insert = registry.insert(HostId::new("off").unwrap(), endpoint);
        started.runtime.block_on(insert).unwrap();
        started
    }

    #[test]
    fn the_pages_streams_open_again_before_a_host_that_is_off_answers() {
        const SOONER_THAN_A_CALL_ENDS: Duration = Duration::from_secs(5);
        let (_off, silent) = listener();
        let (_thief, taken) = listener();
        let mut started = with_a_silent_host(silent);
        let origins = Arc::new(ExactOrigins::new(vec![], CORE_ORIGIN));
        let transport = Arc::clone(&started.transport);
        let entered = started.runtime.enter();
        let relay = Relay::start_on(Taken(taken), transport, origins, RelayConfig::default());
        drop(entered);
        started.relay = Arc::new(relay.unwrap());
        let mut ports = started.relay.port_changes();
        started.come_back();
        let moved = started.runtime.block_on(async {
            tokio::time::timeout(SOONER_THAN_A_CALL_ENDS, ports.changed()).await
        });
        assert!(moved.is_ok(), "the relay waits for the host");
    }

    #[test]
    fn a_phone_knows_the_hosts_it_was_paired_with_and_no_other() {
        for hosts in [vec![], vec!["studio"], vec!["laptop", "studio"]] {
            let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
            let ends = (&paired(&hosts), &tokens);
            let started = Connection::start(Path::new(HOME), ends, &Inbox::default()).unwrap();
            let listed = started.places().hosts();
            let listed: Vec<_> = listed.iter().map(|host| host.id.as_str()).collect();
            assert_eq!(listed, hosts);
            assert_eq!(started.theme(None), SpaceTheme::default());
        }
    }

    #[test]
    fn a_start_blocks_no_thread_and_the_relay_is_open_after_it() {
        let runtime = tokio::runtime::Builder::new_current_thread().build();
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let registry = paired(&[]);
        let started = runtime.unwrap().block_on(async {
            Connection::start(Path::new(HOME), (&registry, &tokens), &Inbox::default())
        });
        let relay = started.unwrap().relay;
        assert_ne!(relay.addr().port(), 0);
    }
}

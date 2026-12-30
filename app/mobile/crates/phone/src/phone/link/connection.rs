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
        let relay = Arc::new(runtime.block_on(Relay::serve(Arc::clone(&transport), CORE_ORIGIN))?);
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
        self.runtime.spawn(wake(transport, relay));
    }
}

async fn wake(
    transport: Arc<Transport>,
    relay: Arc<Relay>,
) {
    transport.resume().await;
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
    use protocol::HostId;
    use sidebar::HostChoice as _;
    use transport::{Endpoint, MemoryTokenStore};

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
}

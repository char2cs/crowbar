use std::cell::RefCell;
use std::path::Path;
use std::rc::Rc;
use std::sync::Arc;

use daemonapi::CORE_ORIGIN;
use gradient::SpaceTheme;
use protocol::DaemonTransport;
use sidebar::Sink;
use store::{Follower, HostDesk, Ports, SettingsAdapter, Store, StoredTheme, SystemFonts};
use threadview::Source;
use tokio::runtime::{Handle, Runtime};
use transport::{HostRegistry, Relay, ShellTransport, TokenStore, Transport};

use crate::phone::link::error::Result;
use crate::phone::link::host_folders::HostFolders;
use crate::phone::link::inbox::Inbox;
use crate::phone::shown::hosts::Hosts;

const SETTINGS_FILE: &str = "settings.json";
const THREADS: usize = 2;

pub struct Connection {
    store: Rc<Store>,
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
        let relay = Relay::open(runtime.handle(), Arc::clone(&transport), CORE_ORIGIN)?;
        let relay = Arc::new(relay);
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
            store: Rc::new(store),
            settings,
            transport,
            relay,
            runtime,
        })
    }

    pub fn places(&self) -> impl Source + 'static {
        self.store.view(Follower::MAIN)
    }

    pub fn folders(
        &self,
        inbox: &Inbox,
    ) -> HostFolders {
        HostFolders {
            store: Rc::clone(&self.store),
            signal: inbox.signal(),
            opened: RefCell::default(),
        }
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

    fn read(
        &self,
        thread: Option<&str>,
    ) {
        self.store.follow(Follower::MAIN, thread);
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
    use sidebar::HostChoice as _;
    use transport::MemoryTokenStore;

    use super::*;
    use crate::phone::shown::test_support::linked::paired;

    const HOME: &str = "/nonexistent-crowbar-home";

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

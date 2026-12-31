mod hosting;
mod offered;

use std::path::Path;
use std::rc::Rc;
use std::sync::Arc;

use daemonapi::CORE_ORIGIN;
use protocol::DaemonTransport;
use store::{HostDesk, Ports, SettingsAdapter, Store, SystemFonts};
use tokio::runtime::{Handle, Runtime};
use transport::{HostRegistry, Relay, ShellTransport, TokenStore, Transport};

use crate::phone::link::error::Result;
use crate::phone::link::inbox::Inbox;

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
            store: Rc::new(store),
            settings,
            transport,
            relay,
            runtime,
        })
    }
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
    use gradient::SpaceTheme;
    use sidebar::HostChoice as _;
    use transport::MemoryTokenStore;

    use super::*;
    use crate::phone::shown::hosts::Hosts as _;
    use crate::phone::shown::test_support::linked::paired;

    const HOME: &str = "/nonexistent-crowbar-home";

    #[test]
    fn a_phone_knows_the_hosts_it_was_paired_with_and_no_other() {
        const CASES: [&[&str]; 3] = [&[], &["studio"], &["laptop", "studio"]];
        for hosts in CASES {
            let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
            let ends = (&paired(hosts), &tokens);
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

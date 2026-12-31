mod composing;
mod hosting;
mod offered;
mod page_host;
mod serving;
pub(crate) mod working;

use std::path::Path;
use std::rc::Rc;
use std::sync::Arc;
use std::time::Duration;

use daemonapi::CORE_ORIGIN;
use protocol::DaemonTransport;
use store::extensions::HostExtensionSet;
use store::{HostDesk, Ports, SettingsAdapter, Store, SystemFonts};
use tokio::runtime::{Handle, Runtime};
use transport::{HostRegistry, Relay, ShellTransport, TokenStore, Transport};

use crate::phone::link::error::Result;
use crate::phone::link::inbox::Inbox;

const SETTINGS_FILE: &str = "settings.json";
const THREADS: usize = 2;
pub(crate) const LONGEST_WAIT: Duration = Duration::from_secs(5);

pub struct Connection {
    store: Rc<Store>,
    settings: SettingsAdapter,
    transport: Arc<Transport>,
    relay: Arc<Relay>,
    daemons: Arc<dyn DaemonTransport>,
    extensions: Arc<HostExtensionSet>,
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
        own: (&Inbox, SystemFonts),
    ) -> Result<Self> {
        let (inbox, fonts) = own;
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
        let extensions = Arc::clone(&desk.extensions);
        let ports = Ports {
            desk,
            signal: inbox.signal(),
            outcome: inbox.sink(),
            longest_wait: LONGEST_WAIT,
        };
        let store = Store::start(runtime.handle(), &daemons, hosts, ports);
        let file = directory.join(SETTINGS_FILE);
        let settings = store.settings(file, inbox.signal(), fonts)?;
        Ok(Self {
            store: Rc::new(store),
            settings,
            transport,
            relay,
            daemons,
            extensions,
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
    use keymap::ShellCommand;
    use settings::{KEYBINDING_OVERRIDES, Key, LookChoice, Write as _};
    use sidebar::HostChoice as _;
    use transport::MemoryTokenStore;

    use super::*;
    use crate::phone::shown::ports::hosts::Hosts as _;
    use crate::phone::shown::test_support::linked::paired;

    const HOME: &str = "/nonexistent-crowbar-home";

    #[test]
    fn a_phone_knows_the_hosts_it_was_paired_with_and_no_other() {
        const CASES: [&[&str]; 3] = [&[], &["studio"], &["laptop", "studio"]];
        for hosts in CASES {
            let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
            let ends = (&paired(hosts), &tokens);
            let own = (&Inbox::default(), SystemFonts::default());
            let started = Connection::start(Path::new(HOME), ends, own).unwrap();
            let listed = started.places().hosts();
            let listed: Vec<_> = listed.iter().map(|host| host.id.as_str()).collect();
            assert_eq!(listed, hosts);
            assert_eq!(started.theme(None), SpaceTheme::default());
        }
    }

    #[test]
    fn what_is_chosen_in_the_settings_is_what_the_app_reads() {
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let ends = (&paired(&[]), &tokens);
        let own = (&Inbox::default(), SystemFonts::default());
        let started = Connection::start(Path::new(HOME), ends, own).unwrap();
        let settings = started.settings();
        let chord = [("agent.newChat".to_owned(), "mod+shift+y".to_owned())];
        for (key, value) in [
            (LookChoice::MODE, "dark".into()),
            (KEYBINDING_OVERRIDES, settings::Value::Map(chord.into())),
        ] {
            settings.set(&Key::from(key), value).unwrap();
        }
        assert_eq!(started.look().mode.as_deref(), Some("dark"));
        let keymap = started.keymap();
        let chord = keymap.chord_of(ShellCommand::NewChat);
        assert_eq!(chord, Some("mod+shift+y"));
    }

    #[test]
    fn a_start_blocks_no_thread_and_the_relay_is_open_after_it() {
        let runtime = tokio::runtime::Builder::new_current_thread().build();
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let registry = paired(&[]);
        let started = runtime.unwrap().block_on(async {
            let own = (&Inbox::default(), SystemFonts::default());
            Connection::start(Path::new(HOME), (&registry, &tokens), own)
        });
        let relay = started.unwrap().relay;
        assert_ne!(relay.addr().port(), 0);
    }
}

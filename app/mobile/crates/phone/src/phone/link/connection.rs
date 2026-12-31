use std::path::Path;
use std::sync::Arc;

use daemonapi::CORE_ORIGIN;
use gradient::SpaceTheme;
use keymap::Keymap;
use protocol::DaemonTransport;
use settings::{
    KEYBINDING_OVERRIDES, KEYBINDING_PRESET, Key, LookChoice, Read as _, chosen_chords,
};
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
        let ports = Ports {
            desk,
            signal: inbox.signal(),
            outcome: inbox.sink(),
        };
        let store = Store::start(runtime.handle(), &daemons, hosts, ports);
        let file = directory.join(SETTINGS_FILE);
        let settings = store.settings(file, inbox.signal(), fonts)?;
        Ok(Self {
            store,
            settings,
            transport,
            relay,
            runtime,
        })
    }

    pub fn settings(&self) -> SettingsAdapter {
        self.settings.clone()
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

    fn look(&self) -> LookChoice {
        LookChoice::read(&self.settings)
    }

    fn keymap(&self) -> Keymap {
        let stored = |key: &str| self.settings.get(&Key::from(key));
        let (own, preset) = (stored(KEYBINDING_OVERRIDES), stored(KEYBINDING_PRESET));
        Keymap::with_overrides(chosen_chords(own.as_ref(), preset.as_ref()))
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
    use keymap::ShellCommand;
    use settings::Write as _;
    use std::io;
    use std::result::Result as StdResult;
    use std::sync::Mutex;
    use std::sync::mpsc::{Receiver, channel};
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

    struct Unplaced;

    impl Acceptor for Unplaced {
        type Stream = Empty;

        fn local_port(&self) -> io::Result<u16> {
            Ok(0)
        }

        async fn accept(&mut self) -> io::Result<Self::Stream> {
            std::future::pending().await
        }
    }

    struct SilentUntil(Mutex<Receiver<()>>);

    impl TokenStore for SilentUntil {
        fn load_entry(
            &self,
            _: &str,
        ) -> StdResult<Option<String>, transport::Error> {
            let _ended = self.0.lock().unwrap().recv();
            Ok(None)
        }

        fn set(
            &self,
            _: &str,
            _: &str,
        ) -> StdResult<(), transport::Error> {
            Ok(())
        }

        fn delete(
            &self,
            _: &str,
        ) -> StdResult<(), transport::Error> {
            Ok(())
        }
    }

    #[test]
    fn the_pages_streams_open_again_before_a_host_that_is_off_answers() {
        const SOONER_THAN_A_CALL_ENDS: Duration = Duration::from_secs(5);
        let (end, ended) = channel();
        let tokens: Arc<dyn TokenStore> = Arc::new(SilentUntil(Mutex::new(ended)));
        let ends = (&paired(&["off"]), &tokens);
        let own = (&Inbox::default(), SystemFonts::default());
        let mut started = Connection::start(Path::new(HOME), ends, own).unwrap();
        let origins = Arc::new(ExactOrigins::new(vec![], CORE_ORIGIN));
        let transport = Arc::clone(&started.transport);
        let entered = started.runtime.enter();
        let relay = Relay::start_on(Unplaced, transport, origins, RelayConfig::default());
        drop(entered);
        started.relay = Arc::new(relay.unwrap());
        let mut ports = started.relay.port_changes();
        started.come_back();
        let placed = started.runtime.block_on(async {
            tokio::time::timeout(SOONER_THAN_A_CALL_ENDS, ports.changed()).await
        });
        drop(end);
        assert!(placed.is_ok(), "the relay waits for the host");
    }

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

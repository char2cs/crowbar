use std::sync::Arc;

use gradient::SpaceTheme;
use keymap::Keymap;
use protocol::HostId;
use settings::{
    KEYBINDING_OVERRIDES, KEYBINDING_PRESET, Key, LookChoice, Read as _, chosen_chords,
};
use store::{Follower, StoredTheme};
use tokio::runtime::Handle;
use transport::{Relay, Transport};

use crate::phone::link::connection::Connection;
use crate::phone::link::error::Result;
use crate::phone::shown::ports::hosts::Hosts;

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

    fn read(
        &self,
        thread: Option<&str>,
    ) {
        self.store.follow(Follower::MAIN, thread);
    }

    fn line(&self) -> (Arc<Transport>, Handle) {
        (Arc::clone(&self.transport), self.runtime.handle().clone())
    }

    fn adopt(
        &self,
        host: &HostId,
        client: &str,
    ) -> Result<()> {
        let registry = self.transport.registry();
        Ok(self.store.adopt(host, registry, client.to_owned())?)
    }

    fn deliver_settings(&self) {
        self.settings.deliver_pending();
    }

    fn leave(&self) {
        self.store.presence().leave();
    }

    fn come_back(&self) {
        let (transport, relay) = (Arc::clone(&self.transport), Arc::clone(&self.relay));
        let presence = self.store.presence().clone();
        self.runtime.spawn(async move {
            reopen(relay).await;
            let called = transport.resume();
            presence.come_back();
            called.await;
        });
    }
}

async fn reopen(relay: Arc<Relay>) {
    let reopened = relay.reopen().await;
    reopened.map_or_else(|error| tell_of_shut_streams(&error), |_| ());
}

fn tell_of_shut_streams(error: &transport::Error) {
    tracing::error!(%error, "the streams of the pages stay shut");
}

#[cfg(test)]
mod tests {
    use std::io;
    use std::path::Path;
    use std::result::Result as StdResult;
    use std::sync::Mutex;
    use std::sync::mpsc::{Receiver, channel};
    use std::time::Duration;

    use daemonapi::CORE_ORIGIN;
    use store::SystemFonts;
    use tokio::io::Empty;
    use transport::{Acceptor, ExactOrigins, RelayConfig, TokenStore};

    use super::*;
    use crate::phone::link::inbox::Inbox;
    use crate::phone::shown::test_support::linked::paired;

    const HOME: &str = "/nonexistent-crowbar-home";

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
}

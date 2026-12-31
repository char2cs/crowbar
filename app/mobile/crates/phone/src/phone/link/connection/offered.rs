use std::cell::RefCell;
use std::rc::Rc;

use sidebar::Sink;
use store::{Follower, SettingsAdapter};
use threadview::Source;

use crate::phone::link::connection::Connection;
use crate::phone::link::host_extensions::HostExtensions;
use crate::phone::link::host_folders::HostFolders;
use crate::phone::link::inbox::Inbox;

impl Connection {
    pub fn settings(&self) -> SettingsAdapter {
        self.settings.clone()
    }

    pub fn places(&self) -> impl Source + 'static {
        self.store.view(Follower::MAIN).naming_unpaired_hosts()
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

    pub fn extensions(&self) -> HostExtensions {
        HostExtensions {
            commands: self.store.commands(Follower::MAIN),
        }
    }

    pub fn commands(&self) -> impl Sink + 'static {
        self.store.commands(Follower::MAIN)
    }
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::sync::Arc;

    use sidebar::{Command, HostChoice as _, HostId};
    use store::SystemFonts;
    use threadview::{Extensions as _, Folders as _};
    use transport::{MemoryTokenStore, TokenStore};

    use super::*;
    use crate::phone::shown::test_support::linked::paired;

    #[test]
    fn what_a_phone_offers_its_pages_speaks_of_the_same_hosts() {
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let inbox = Inbox::default();
        let own = (&inbox, SystemFonts::default());
        let home = Path::new("/nonexistent-crowbar-home");
        let started = Connection::start(home, (&paired(&["studio"]), &tokens), own).unwrap();
        let studio = HostId::from("studio");
        let shown = started
            .commands()
            .dispatch(Command::SelectHost(studio.clone()));
        assert!(shown.is_ok(), "{shown:?}");
        assert_eq!(started.places().shown_host(), Some(studio.clone()));
        assert!(started.extensions().dialog_gone(("ghost", "git")).is_some());
        assert!(started.folders(&inbox).listing(&studio, "/").is_none());
    }
}

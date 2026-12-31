use std::path::Path;
use std::rc::Rc;
use std::sync::Arc;

use codeview::Parts;
use daemonapi::FakeDaemon;
use editorview::{MemoryDraftFile, memory_drafts};
use gpui::Entity;
use panehost::PaneHost;
use protocol::{DaemonTransport, HostId};
use store::{HostDesk, Ports, Store, SystemFonts};
use tokio::runtime::Runtime;
use transport::{Endpoint, HostRegistry, MemoryTokenStore, TokenStore};
use ui::ToastQueue;
use webview::ParentWindow;

use crate::phone::link::connection::working::parts;
use crate::phone::link::connection::{Connection, LONGEST_WAIT};
use crate::phone::link::inbox::Inbox;

const HOME: &str = "/nonexistent-crowbar-home";

pub(crate) struct Linked {
    pub(crate) store: Rc<Store>,
    pub(crate) daemon: Arc<FakeDaemon>,
    pub(crate) inbox: Inbox,
    runtime: Runtime,
}

impl Linked {
    pub(crate) fn parts(
        &self,
        pages: (PaneHost, ParentWindow),
        toasts: Entity<ToastQueue>,
    ) -> Parts {
        let daemons: Arc<dyn DaemonTransport> = Arc::clone(&self.daemon) as _;
        let line = (daemons, self.runtime.handle().clone());
        let drafts = memory_drafts(&MemoryDraftFile::default());
        parts((&self.store, line), (drafts, pages), toasts).expect("the parts of a workspace")
    }

    pub(crate) fn hear_a_change(&self) {
        let changes = self.inbox.changes();
        self.runtime.block_on(changes.recv()).expect("a change");
    }
}

pub(crate) fn paired(ids: &[&str]) -> Arc<HostRegistry> {
    let registry = Arc::new(HostRegistry::in_memory());
    let runtime = runtime();
    for id in ids.iter().map(|id| HostId::new(*id).unwrap()) {
        let endpoint = Endpoint::parse("192.0.2.1:9").unwrap();
        runtime.block_on(registry.insert(id, endpoint)).unwrap();
    }
    registry
}

pub(crate) fn started(ids: &[&str]) -> Connection {
    let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
    let own = (&Inbox::default(), SystemFonts::default());
    Connection::start(Path::new(HOME), (&paired(ids), &tokens), own).expect("a connection")
}

pub(crate) fn linked(ids: &[&str]) -> Linked {
    let (runtime, inbox, registry) = (runtime(), Inbox::default(), paired(ids));
    let daemon = FakeDaemon::shared();
    let daemons: Arc<dyn DaemonTransport> = Arc::clone(&daemon) as _;
    let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
    let desk = HostDesk::open(Path::new(HOME), (&registry, tokens), &daemons).unwrap();
    let hosts = desk.paired(&registry);
    let ports = Ports {
        desk,
        signal: inbox.signal(),
        outcome: inbox.sink(),
        longest_wait: LONGEST_WAIT,
    };
    let store = Rc::new(Store::start(runtime.handle(), &daemons, hosts, ports));
    Linked {
        store,
        daemon,
        inbox,
        runtime,
    }
}

fn runtime() -> Runtime {
    let mut runtime = tokio::runtime::Builder::new_current_thread();
    runtime.enable_all().build().unwrap()
}

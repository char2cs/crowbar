use std::path::Path;
use std::rc::Rc;
use std::sync::Arc;

use daemonapi::FakeDaemon;
use protocol::{DaemonTransport, HostId};
use store::{HostDesk, Ports, Store};
use tokio::runtime::Runtime;
use transport::{Endpoint, HostRegistry, MemoryTokenStore, TokenStore};

use crate::phone::link::inbox::Inbox;

const HOME: &str = "/nonexistent-crowbar-home";

pub(crate) struct Linked {
    pub(crate) store: Rc<Store>,
    pub(crate) daemon: Arc<FakeDaemon>,
    pub(crate) inbox: Inbox,
    runtime: Runtime,
}

impl Linked {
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

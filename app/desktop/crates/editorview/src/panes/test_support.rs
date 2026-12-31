use std::path::Path;
use std::sync::Arc;
use std::time::Duration;

use daemonapi::NoDaemon;
use protocol::DaemonTransport;
use store::{HostDesk, Ports, Store};
use tokio::runtime::{Builder, Runtime};
use transport::{HostRegistry, MemoryTokenStore};

pub(crate) struct Data {
    pub(crate) store: Store,
    _runtime: Runtime,
}

pub(crate) fn data() -> Data {
    let runtime = Builder::new_current_thread().build().unwrap();
    let transport: Arc<dyn DaemonTransport> = Arc::new(NoDaemon::timing_out());
    let registry = Arc::new(HostRegistry::in_memory());
    let tokens = Arc::new(MemoryTokenStore::default());
    let home = Path::new("/nonexistent-crowbar-home");
    let desk = HostDesk::open(home, (&registry, tokens), &transport).unwrap();
    let ports = Ports {
        desk,
        signal: Arc::new(|| {}),
        outcome: Arc::new(|_| {}),
        longest_wait: Duration::from_secs(30),
    };
    Data {
        store: Store::start(runtime.handle(), &transport, Vec::new(), ports),
        _runtime: runtime,
    }
}

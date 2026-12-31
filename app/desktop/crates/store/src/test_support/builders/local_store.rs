use std::sync::Arc;

use crate::model::live::HostSpec;
use crate::store::Ports;
use crate::store::Store;

use crate::test_support::{FakeDaemon, FakeFiles, LONGEST_WAIT, desk, desk_on, quiet};

pub(crate) fn local_store(hosts: usize) -> Store {
    store_over((hosts, FakeDaemon::shared()), desk())
}

pub(crate) fn local_store_over(daemon: Arc<FakeDaemon>) -> Store {
    store_over((1, daemon), desk())
}

pub(crate) fn local_store_on(files: &Arc<FakeFiles>) -> Store {
    store_over((1, FakeDaemon::shared()), desk_on(files))
}

fn store_over(
    (hosts, daemon): (usize, Arc<FakeDaemon>),
    desk: crate::model::live::HostDesk,
) -> Store {
    let transport: Arc<dyn protocol::DaemonTransport> = daemon;
    let spec = HostSpec {
        id: "local".into(),
        name: "This computer".into(),
        endpoint: None,
    };
    let wiring = Ports {
        desk,
        signal: quiet(),
        outcome: Arc::new(|_| ()),
        longest_wait: LONGEST_WAIT,
    };
    let specs = std::iter::repeat_n(spec, hosts).collect();
    Store::start(
        &tokio::runtime::Handle::current(),
        &transport,
        specs,
        wiring,
    )
}

use std::sync::Arc;

use crate::live::HostSpec;
use crate::store::Ports;
use crate::store::Store;

use super::{FakeDaemon, FakeFiles, desk, desk_on, quiet};

pub(crate) fn local_store(hosts: usize) -> Store {
    store_over(hosts, desk())
}

/// A launch of the app over the `files` an earlier one may have left.
pub(crate) fn local_store_on(files: &Arc<FakeFiles>) -> Store {
    store_over(1, desk_on(files))
}

fn store_over(
    hosts: usize,
    desk: crate::live::HostDesk,
) -> Store {
    let transport: Arc<dyn protocol::DaemonTransport> = FakeDaemon::shared();
    let spec = HostSpec {
        id: "local".into(),
        name: "This computer".into(),
        endpoint: None,
    };
    let wiring = Ports {
        desk,
        signal: quiet(),
        outcome: Arc::new(|_| ()),
    };
    let specs = std::iter::repeat_n(spec, hosts).collect();
    Store::start(
        &tokio::runtime::Handle::current(),
        &transport,
        specs,
        wiring,
    )
}

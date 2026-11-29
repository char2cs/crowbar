use std::sync::Arc;

use crate::live::HostSpec;
use crate::store::Ports;
use crate::store::Store;

use super::{FakeDaemon, FakeFiles, desk, desk_on, quiet};

pub(crate) fn paired_store(id: &str) -> Store {
    paired_over(id, desk())
}

/// [`paired_store`] over the `files` an earlier launch may have left.
pub(crate) fn paired_store_on(
    id: &str,
    files: &Arc<FakeFiles>,
) -> Store {
    paired_over(id, desk_on(files))
}

fn paired_over(
    id: &str,
    desk: crate::live::HostDesk,
) -> Store {
    let transport: Arc<dyn protocol::DaemonTransport> = FakeDaemon::shared();
    let local = HostSpec {
        id: "local".into(),
        name: "This computer".into(),
        endpoint: None,
    };
    let paired = HostSpec {
        id: id.into(),
        name: format!("{id} name"),
        endpoint: Some("127.0.0.1:4747".into()),
    };
    let wiring = Ports {
        desk,
        signal: quiet(),
        outcome: Arc::new(|_| ()),
    };
    Store::start(
        &tokio::runtime::Handle::current(),
        &transport,
        vec![local, paired],
        wiring,
    )
}

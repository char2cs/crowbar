use std::sync::Arc;

use crate::model::live::HostSpec;
use crate::store::Ports;
use crate::store::Store;

use crate::test_support::{FakeDaemon, FakeFiles, LONGEST_WAIT, desk, desk_on, quiet};

pub(crate) fn paired_store(id: &str) -> Store {
    paired_over(id, desk())
}

pub(crate) fn paired_store_on(
    id: &str,
    files: &Arc<FakeFiles>,
) -> Store {
    paired_over(id, desk_on(files))
}

fn paired_over(
    id: &str,
    desk: crate::model::live::HostDesk,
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
        longest_wait: LONGEST_WAIT,
    };
    Store::start(
        &tokio::runtime::Handle::current(),
        &transport,
        vec![local, paired],
        wiring,
    )
}

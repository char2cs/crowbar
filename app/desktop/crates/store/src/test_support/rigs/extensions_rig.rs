use std::sync::Arc;

use daemonapi::{Client, FakeDaemon};
use protocol::{DaemonTransport, HostId};

use crate::extensions::{Changed, HostExtensions};

pub(crate) fn host_over(
    contributions: &str,
    records: &str,
) -> HostExtensions {
    let daemon = FakeDaemon::shared();
    daemon.ok("GET", "/v1/extensions/contributions", contributions);
    daemon.ok("GET", "/v1/extensions", records);
    daemon.ok("GET", "/v1/permissions", "[]");
    daemon.ok("GET", "/v1/settings", "[]");
    let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
    HostExtensions::new(
        Client::new(transport, HostId::new("local").unwrap()),
        Changed::new(|_| ()),
    )
}

pub(crate) async fn connected(
    contributions: &str,
    records: &str,
) -> HostExtensions {
    let extensions = host_over(contributions, records);
    extensions.connect().await.unwrap();
    extensions
}

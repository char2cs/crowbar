use std::sync::Arc;

use daemonapi::Client;
use tokio::sync::OnceCell;

use crate::error::Result;
use crate::extensions::host_extensions::HostExtensions;

pub(crate) struct Connected {
    pub(crate) extensions: Arc<HostExtensions>,
    first_read: OnceCell<()>,
}

impl Connected {
    pub(crate) fn new(client: Client) -> Self {
        Self {
            extensions: Arc::new(HostExtensions::new(client)),
            first_read: OnceCell::new(),
        }
    }

    pub(crate) async fn connect_once(&self) -> Result<()> {
        self.first_read
            .get_or_try_init(|| self.extensions.connect())
            .await
            .copied()
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::FakeDaemon;
    use protocol::{DaemonTransport, HostId};

    use super::*;

    const CONTRIBUTIONS: &str = r#"{"cursor":1,"extensions":[]}"#;
    const RECORDS: &str = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#;

    #[tokio::test]
    async fn the_first_successful_read_is_the_only_one() {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", "/v1/extensions/contributions", CONTRIBUTIONS);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let connected = Connected::new(Client::new(transport, HostId::new("lab").unwrap()));
        connected.connect_once().await.unwrap();
        connected.connect_once().await.unwrap();
        let reads = daemon
            .seen()
            .iter()
            .filter(|seen| seen.path == "/v1/extensions/contributions")
            .count();
        assert_eq!(reads, 1);
    }
}

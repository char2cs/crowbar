use std::sync::Arc;

use daemonapi::{Client, Dial};
use tokio::sync::OnceCell;
use tokio::task::JoinHandle;

use crate::error::Result;
use crate::extensions::runtime::follow::change_feed::changed::Changed;
use crate::extensions::runtime::follow::follower::Follower;
use crate::extensions::runtime::host::host_extensions::HostExtensions;

pub(crate) struct Connected {
    pub(crate) extensions: Arc<HostExtensions>,
    dial: Arc<dyn Dial>,
    following: OnceCell<JoinHandle<()>>,
}

impl Connected {
    pub(crate) fn new(
        client: Client,
        dial: Arc<dyn Dial>,
        changed: Changed,
    ) -> Self {
        Self {
            extensions: Arc::new(HostExtensions::new(client, changed)),
            dial,
            following: OnceCell::new(),
        }
    }

    pub(crate) async fn connect_once(&self) -> Result<()> {
        let follower = || Follower::new(Arc::clone(&self.extensions), Arc::clone(&self.dial));
        self.following
            .get_or_try_init(|| follower().start())
            .await
            .map(|_| ())
    }
}

impl Drop for Connected {
    fn drop(&mut self) {
        if let Some(following) = self.following.get() {
            following.abort();
        }
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::FakeDaemon;
    use protocol::{DaemonTransport, HostId};

    use super::*;
    use crate::extensions::test_support::peer::pair;
    use crate::extensions::test_support::scripted_dial::ScriptedDial;

    const CONTRIBUTIONS: &str = r#"{"extensions":[]}"#;
    const RECORDS: &str = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#;

    #[tokio::test]
    async fn the_first_successful_read_is_the_only_one() {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", "/v1/extensions/contributions", CONTRIBUTIONS);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let (connection, _peer) = pair();
        let dial = Arc::new(ScriptedDial::of(vec![connection]));
        let client = Client::new(transport, HostId::new("lab").unwrap());
        let connected = Connected::new(client, dial, Changed::new(|_| ()));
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

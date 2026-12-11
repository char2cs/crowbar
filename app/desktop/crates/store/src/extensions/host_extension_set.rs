use std::collections::HashMap;
use std::sync::{Arc, Mutex, PoisonError};

use daemonapi::Client;
use protocol::{DaemonTransport, HostId};
use tokio::sync::OnceCell;

use crate::error::Result;
use crate::extensions::host_extensions::HostExtensions;

pub struct HostExtensionSet {
    transport: Arc<dyn DaemonTransport>,
    hosts: Mutex<HashMap<HostId, Arc<Connected>>>,
}

struct Connected {
    extensions: Arc<HostExtensions>,
    first_read: OnceCell<()>,
}

impl std::fmt::Debug for HostExtensionSet {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("HostExtensionSet").finish_non_exhaustive()
    }
}

impl HostExtensionSet {
    pub fn new(transport: Arc<dyn DaemonTransport>) -> Self {
        Self {
            transport,
            hosts: Mutex::default(),
        }
    }

    pub fn on(
        &self,
        host: &HostId,
    ) -> Arc<HostExtensions> {
        Arc::clone(&self.connected(host).extensions)
    }

    fn connected(
        &self,
        host: &HostId,
    ) -> Arc<Connected> {
        let mut hosts = self.hosts.lock().unwrap_or_else(PoisonError::into_inner);
        let instance = hosts.entry(host.clone()).or_insert_with(|| {
            let client = Client::new(Arc::clone(&self.transport), host.clone());
            Arc::new(Connected {
                extensions: Arc::new(HostExtensions::new(client)),
                first_read: OnceCell::new(),
            })
        });
        Arc::clone(instance)
    }

    pub fn forget(
        &self,
        host: &HostId,
    ) {
        self.hosts
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .remove(host);
    }

    pub async fn ui_digest(
        &self,
        host: &HostId,
        extension: &str,
    ) -> Result<Option<String>> {
        let connected = self.connected(host);
        connected
            .first_read
            .get_or_try_init(|| connected.extensions.connect())
            .await?;
        Ok(digest_of(&connected.extensions, extension))
    }
}

fn digest_of(
    extensions: &HostExtensions,
    extension: &str,
) -> Option<String> {
    extensions
        .entries()
        .into_iter()
        .find(|entry| entry.id == extension && !entry.ui_digest.is_empty())
        .map(|entry| entry.ui_digest)
}

#[cfg(test)]
mod tests {
    use daemonapi::FakeDaemon;

    use super::*;

    const CONTRIBUTIONS: &str = concat!(
        r#"{"cursor":1,"extensions":["#,
        r#"{"id":"git","name":"Git","uiDigest":"sha256:ab"},"#,
        r#"{"id":"plain","name":"Plain"}]}"#,
    );
    const RECORDS: &str = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#;

    fn serve(daemon: &FakeDaemon) {
        daemon.ok("GET", "/v1/extensions/contributions", CONTRIBUTIONS);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
    }

    fn set_over(daemon: &Arc<FakeDaemon>) -> HostExtensionSet {
        serve(daemon);
        HostExtensionSet::new(Arc::<FakeDaemon>::clone(daemon))
    }

    fn contribution_reads(daemon: &FakeDaemon) -> usize {
        daemon
            .seen()
            .iter()
            .filter(|seen| seen.path == "/v1/extensions/contributions")
            .count()
    }

    async fn ask_thrice(
        set: &HostExtensionSet,
        host: &HostId,
    ) {
        for _ in 0..3 {
            set.ui_digest(host, "git").await.unwrap();
        }
    }

    fn host(id: &str) -> HostId {
        HostId::new(id).unwrap()
    }

    async fn assert_digests(
        set: &HostExtensionSet,
        host: &HostId,
        cases: [(&str, Option<&str>); 3],
    ) {
        for (extension, expected) in cases {
            let digest = set.ui_digest(host, extension).await.unwrap();
            assert_eq!(digest.as_deref(), expected, "{extension}");
        }
    }

    #[tokio::test]
    async fn a_host_has_one_instance_and_reports_only_the_digest_it_recorded() {
        let daemon = FakeDaemon::shared();
        let set = set_over(&daemon);
        let lab = host("lab");
        let cases = [
            ("git", Some("sha256:ab")),
            ("plain", None),
            ("absent", None),
        ];
        assert_digests(&set, &lab, cases).await;
        assert!(Arc::ptr_eq(&set.on(&host("lab")), &set.on(&host("lab"))));
        assert!(!Arc::ptr_eq(&set.on(&host("lab")), &set.on(&host("box"))));
    }

    #[tokio::test]
    async fn a_host_is_read_once_on_first_use() {
        let daemon = FakeDaemon::shared();
        let set = set_over(&daemon);
        let lab = host("lab");
        ask_thrice(&set, &lab).await;
        assert_eq!(contribution_reads(&daemon), 1);
    }

    #[tokio::test]
    async fn a_failed_first_read_is_retried_on_the_next_ask() {
        let daemon = FakeDaemon::shared();
        let set = HostExtensionSet::new(Arc::<FakeDaemon>::clone(&daemon));
        let lab = host("lab");
        assert!(set.ui_digest(&lab, "git").await.is_err());
        serve(&daemon);
        let digest = set.ui_digest(&lab, "git").await.unwrap();
        assert_eq!(digest.as_deref(), Some("sha256:ab"));
    }

    #[tokio::test]
    async fn a_forgotten_host_starts_over_and_an_unreachable_one_has_no_digest() {
        let daemon = FakeDaemon::shared();
        let set = set_over(&daemon);
        let first = set.on(&host("lab"));
        set.forget(&host("lab"));
        assert!(!Arc::ptr_eq(&first, &set.on(&host("lab"))));
        let down = HostExtensionSet::new(FakeDaemon::shared());
        assert!(down.ui_digest(&host("lab"), "git").await.is_err());
    }
}

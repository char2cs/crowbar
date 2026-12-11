use std::collections::HashMap;
use std::sync::{Arc, Mutex, PoisonError};

use daemonapi::Client;
use protocol::{DaemonTransport, HostId};

use crate::error::Result;
use crate::extensions::host_extensions::HostExtensions;

pub struct HostExtensionSet {
    transport: Arc<dyn DaemonTransport>,
    hosts: Mutex<HashMap<HostId, Arc<HostExtensions>>>,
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
        let mut hosts = self.hosts.lock().unwrap_or_else(PoisonError::into_inner);
        let instance = hosts.entry(host.clone()).or_insert_with(|| {
            let client = Client::new(Arc::clone(&self.transport), host.clone());
            Arc::new(HostExtensions::new(client))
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

    pub async fn ui_digests(
        &self,
        host: &HostId,
    ) -> Result<Vec<(String, String)>> {
        let extensions = self.on(host);
        extensions.connect().await?;
        Ok(extensions
            .entries()
            .into_iter()
            .filter(|entry| !entry.ui_digest.is_empty())
            .map(|entry| (entry.id, entry.ui_digest))
            .collect())
    }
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

    fn set_over(daemon: &Arc<FakeDaemon>) -> HostExtensionSet {
        daemon.ok("GET", "/v1/extensions/contributions", CONTRIBUTIONS);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        HostExtensionSet::new(Arc::<FakeDaemon>::clone(daemon))
    }

    fn host(id: &str) -> HostId {
        HostId::new(id).unwrap()
    }

    #[tokio::test]
    async fn a_host_has_one_instance_and_reports_only_the_digests_it_recorded() {
        let daemon = FakeDaemon::shared();
        let set = set_over(&daemon);
        let digests = set.ui_digests(&host("lab")).await.unwrap();
        assert_eq!(digests, [("git".to_owned(), "sha256:ab".to_owned())]);
        assert!(Arc::ptr_eq(&set.on(&host("lab")), &set.on(&host("lab"))));
        assert!(!Arc::ptr_eq(&set.on(&host("lab")), &set.on(&host("box"))));
    }

    #[tokio::test]
    async fn a_forgotten_host_starts_over_and_an_unreachable_one_reports_no_digests() {
        let daemon = FakeDaemon::shared();
        let set = set_over(&daemon);
        let first = set.on(&host("lab"));
        set.forget(&host("lab"));
        assert!(!Arc::ptr_eq(&first, &set.on(&host("lab"))));
        let down = HostExtensionSet::new(FakeDaemon::shared());
        assert!(down.ui_digests(&host("lab")).await.is_err());
    }
}

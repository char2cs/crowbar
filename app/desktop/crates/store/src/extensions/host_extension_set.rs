use std::collections::HashMap;
use std::sync::{Arc, Mutex, PoisonError};

use daemonapi::{CORE_ORIGIN, Client, Dial, RelayDial};
use protocol::{DaemonTransport, HostId};

use crate::error::Result;
use crate::extensions::connected::Connected;
use crate::extensions::host_extensions::HostExtensions;

type Dials = Arc<dyn Fn(&HostId) -> Arc<dyn Dial> + Send + Sync>;

pub struct HostExtensionSet {
    transport: Arc<dyn DaemonTransport>,
    dials: Dials,
    hosts: Mutex<HashMap<HostId, Arc<Connected>>>,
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
        let relay = Arc::clone(&transport);
        let dials: Dials = Arc::new(move |host| {
            Arc::new(RelayDial::new(
                Arc::clone(&relay),
                host.clone(),
                CORE_ORIGIN,
            ))
        });
        Self::with_dials(transport, dials)
    }

    fn with_dials(
        transport: Arc<dyn DaemonTransport>,
        dials: Dials,
    ) -> Self {
        Self {
            transport,
            dials,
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
        let client = Client::new(Arc::clone(&self.transport), host.clone());
        let instance = hosts
            .entry(host.clone())
            .or_insert_with(|| Arc::new(Connected::new(client, (self.dials)(host))));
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
        connected.connect_once().await?;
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
    use std::time::Duration;

    use daemonapi::{Connection, FakeDaemon};

    use super::*;
    use crate::extensions::peer::{Peer, pair};
    use crate::extensions::scripted_dial::ScriptedDial;

    const CONTRIBUTIONS: &str = concat!(
        r#"{"cursor":1,"extensions":["#,
        r#"{"id":"git","name":"Git","uiDigest":"sha256:ab"},"#,
        r#"{"id":"plain","name":"Plain"}]}"#,
    );
    const REINSTALLED: &str = concat!(
        r#"{"cursor":2,"extensions":["#,
        r#"{"id":"git","name":"Git","uiDigest":"sha256:cd"},"#,
        r#"{"id":"plain","name":"Plain"}]}"#,
    );
    const RECORDS: &str = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#;
    const CHANGE: &str = concat!(
        r#"{"t":"signal","scope":"spaces","kind":"extension.changed","#,
        r#""data":{"cursor":2,"id":"git"}}"#,
    );

    fn serve(
        daemon: &FakeDaemon,
        contributions: &str,
    ) {
        daemon.ok("GET", "/v1/extensions/contributions", contributions);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
    }

    fn set_dialling(
        daemon: &Arc<FakeDaemon>,
        connections: Vec<Connection>,
    ) -> HostExtensionSet {
        let dial = Arc::new(ScriptedDial::of(connections));
        let dials: Dials = Arc::new(move |_| Arc::<ScriptedDial>::clone(&dial));
        HostExtensionSet::with_dials(Arc::<FakeDaemon>::clone(daemon), dials)
    }

    fn set_over(daemon: &Arc<FakeDaemon>) -> (HostExtensionSet, Peer) {
        serve(daemon, CONTRIBUTIONS);
        let (connection, peer) = pair();
        (set_dialling(daemon, vec![connection]), peer)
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

    async fn has_digest(
        set: &HostExtensionSet,
        host: &HostId,
        expected: &str,
    ) -> bool {
        let digest = set.ui_digest(host, "git").await.unwrap();
        digest.as_deref() == Some(expected)
    }

    async fn polling(
        set: &HostExtensionSet,
        host: &HostId,
        expected: &str,
    ) {
        while !has_digest(set, host, expected).await {
            tokio::task::yield_now().await;
        }
    }

    async fn until_digest(
        set: &HostExtensionSet,
        host: &HostId,
        expected: &str,
    ) {
        let waiting = polling(set, host, expected);
        tokio::time::timeout(Duration::from_secs(30), waiting)
            .await
            .unwrap();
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
        let (set, _peer) = set_over(&daemon);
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
        let (set, _peer) = set_over(&daemon);
        let lab = host("lab");
        ask_thrice(&set, &lab).await;
        assert_eq!(contribution_reads(&daemon), 1);
    }

    #[tokio::test]
    async fn a_failed_first_read_is_retried_on_the_next_ask() {
        let daemon = FakeDaemon::shared();
        let (first, _kept) = pair();
        let (second, _peer) = pair();
        let set = set_dialling(&daemon, vec![first, second]);
        let lab = host("lab");
        assert!(set.ui_digest(&lab, "git").await.is_err());
        serve(&daemon, CONTRIBUTIONS);
        let digest = set.ui_digest(&lab, "git").await.unwrap();
        assert_eq!(digest.as_deref(), Some("sha256:ab"));
    }

    #[tokio::test]
    async fn a_forgotten_host_starts_over_and_an_unreachable_one_has_no_digest() {
        let daemon = FakeDaemon::shared();
        let (set, _peer) = set_over(&daemon);
        let first = set.on(&host("lab"));
        set.forget(&host("lab"));
        assert!(!Arc::ptr_eq(&first, &set.on(&host("lab"))));
        let down = HostExtensionSet::new(FakeDaemon::shared());
        assert!(down.ui_digest(&host("lab"), "git").await.is_err());
    }

    #[tokio::test]
    async fn a_change_moves_the_digest_and_no_ask_reads_the_host_again() {
        let daemon = FakeDaemon::shared();
        let (set, peer) = set_over(&daemon);
        let lab = host("lab");
        ask_thrice(&set, &lab).await;
        serve(&daemon, REINSTALLED);
        peer.frames.send(CHANGE.to_owned()).await.unwrap();
        until_digest(&set, &lab, "sha256:cd").await;
        let reads = contribution_reads(&daemon);
        ask_thrice(&set, &lab).await;
        assert_eq!(reads, 2);
        assert_eq!(contribution_reads(&daemon), reads);
    }

    #[tokio::test(start_paused = true)]
    async fn a_dropped_stream_is_dialled_again_and_the_registry_read_again() {
        let daemon = FakeDaemon::shared();
        serve(&daemon, CONTRIBUTIONS);
        let (first, first_peer) = pair();
        let (second, mut second_peer) = pair();
        let set = set_dialling(&daemon, vec![first, second]);
        let lab = host("lab");
        ask_thrice(&set, &lab).await;
        serve(&daemon, REINSTALLED);
        drop(first_peer);
        let subscribed = second_peer.requests.recv().await.unwrap();
        assert!(subscribed.contains(r#""op":"sub""#), "{subscribed}");
        until_digest(&set, &lab, "sha256:cd").await;
    }
}

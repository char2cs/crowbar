use std::collections::HashMap;
use std::sync::{Arc, Mutex, PoisonError};

use daemonapi::{CORE_ORIGIN, Client, Dial, RelayDial};
use protocol::{DaemonTransport, HostId};
use tokio::runtime::Handle;

use crate::error::Result;
use crate::extensions::declaration::views::entry_view::EntryView;
use crate::extensions::runtime::follow::change_feed::changed::{Changed, Listeners};
use crate::extensions::runtime::follow::handshake::connected::Connected;
use crate::extensions::runtime::host::host_extensions::HostExtensions;

pub type Dials = Arc<dyn Fn(&HostId) -> Arc<dyn Dial> + Send + Sync>;

pub struct HostExtensionSet {
    transport: Arc<dyn DaemonTransport>,
    dials: Dials,
    hosts: Mutex<HashMap<HostId, Arc<Connected>>>,
    listeners: Listeners,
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

    pub fn with_dials(
        transport: Arc<dyn DaemonTransport>,
        dials: Dials,
    ) -> Self {
        Self {
            transport,
            dials,
            hosts: Mutex::default(),
            listeners: Listeners::default(),
        }
    }

    pub fn on_contributions(
        &self,
        listener: impl Fn(&HostId, &[EntryView]) + Send + Sync + 'static,
    ) {
        self.listeners
            .lock()
            .unwrap_or_else(PoisonError::into_inner)
            .push(Arc::new(listener));
    }

    pub fn on(
        &self,
        host: &HostId,
    ) -> Arc<HostExtensions> {
        Arc::clone(&self.connected(host).extensions)
    }

    pub(crate) fn follow(
        &self,
        host: &HostId,
        handle: &Handle,
    ) -> Arc<HostExtensions> {
        let connected = self.connected(host);
        let extensions = Arc::clone(&connected.extensions);
        handle.spawn(read_once(connected));
        extensions
    }

    fn connected(
        &self,
        host: &HostId,
    ) -> Arc<Connected> {
        let mut hosts = self.hosts.lock().unwrap_or_else(PoisonError::into_inner);
        let client = Client::new(Arc::clone(&self.transport), host.clone());
        let instance = hosts.entry(host.clone()).or_insert_with(|| {
            let changed = self.changed(host);
            Arc::new(Connected::new(client, (self.dials)(host), changed))
        });
        Arc::clone(instance)
    }

    fn changed(
        &self,
        host: &HostId,
    ) -> Changed {
        Changed::toward(Arc::clone(&self.listeners), host.clone())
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

async fn read_once(connected: Arc<Connected>) {
    let read = connected.connect_once().await;
    read.unwrap_or_else(|error| {
        tracing::debug!(%error, "the extensions of a followed host could not be read");
    });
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
    use crate::extensions::test_support::peer::{Peer, pair};
    use crate::extensions::test_support::scripted_dial::ScriptedDial;
    use crate::model::live::{HostSlot, HostSpec, IconCache};
    use crate::model::sidebar::rows::appearance::decor::Decor;

    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"git","name":"Git","uiDigest":"sha256:ab","actions":["#,
        r#"{"id":"git.lock","placement":"menu"},{"id":"git.hover","placement":"hover"}]},"#,
        r#"{"id":"plain","name":"Plain"}]}"#,
    );
    const REINSTALLED: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"git","name":"Git","uiDigest":"sha256:cd"},"#,
        r#"{"id":"plain","name":"Plain"}]}"#,
    );
    const RECORDS: &str = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#;
    const CHANGE: &str = concat!(
        r#"{"t":"signal","scope":"spaces","kind":"extension.changed","#,
        r#""data":{"id":"git","state":"installed","version":"2.0.0"}}"#,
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

    async fn until_idle() {
        tokio::time::sleep(Duration::from_millis(1)).await;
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

    #[tokio::test(start_paused = true)]
    async fn a_followed_host_is_read_without_anyone_asking() {
        let daemon = FakeDaemon::shared();
        let (set, _peer) = set_over(&daemon);
        let followed = set.follow(&host("lab"), &Handle::current());
        until_idle().await;
        assert_eq!(followed.entries().len(), 2);
        assert!(Arc::ptr_eq(&followed, &set.on(&host("lab"))));
    }

    #[tokio::test(start_paused = true)]
    async fn a_followed_host_with_a_disabled_extension_marks_its_owner_off_on_the_slot() {
        let daemon = FakeDaemon::shared();
        let (set, _peer) = set_over(&daemon);
        daemon.ok(
            "GET",
            "/v1/extensions",
            r#"{"extensions":[{"id":"git","desired":"disabled","state":"off"}],"safeMode":{"active":false,"blamed":[]}}"#,
        );
        let followed = set.follow(&host("lab"), &Handle::current());
        until_idle().await;
        let client = Client::new(Arc::<FakeDaemon>::clone(&daemon), host("lab"));
        let spec = HostSpec {
            id: "lab".into(),
            name: "lab".into(),
            endpoint: None,
        };
        let slot = HostSlot::new(spec, client, followed);
        let icons = IconCache::default();
        let decor = Decor::of(&slot, "p", &icons);
        assert!(decor.is_off("git"));
        assert!(!decor.is_off("user"));
    }

    type Heard = Arc<Mutex<Vec<(String, Vec<Vec<String>>)>>>;

    fn record(
        sink: &Heard,
        host: &HostId,
        entries: &[EntryView],
    ) {
        let ids = entries.iter().map(EntryView::menu_item_ids).collect();
        sink.lock().unwrap().push((host.to_string(), ids));
    }

    #[tokio::test(start_paused = true)]
    async fn listeners_hear_each_host_with_its_entries_on_connect_and_after_a_change() {
        let daemon = FakeDaemon::shared();
        let (set, peer) = set_over(&daemon);
        let heard = Heard::default();
        let sink = Arc::clone(&heard);
        set.on_contributions(move |host, entries| record(&sink, host, entries));
        set.ui_digest(&host("lab"), "git").await.unwrap();
        serve(&daemon, REINSTALLED);
        peer.frames.send(CHANGE.to_owned()).await.unwrap();
        until_idle().await;
        let heard = heard.lock().unwrap();
        assert_eq!(
            *heard,
            vec![
                ("lab".to_owned(), vec![vec!["git.lock".to_owned()], vec![]]),
                ("lab".to_owned(), vec![vec![], vec![]]),
            ]
        );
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

    #[tokio::test(start_paused = true)]
    async fn a_change_moves_the_digest_and_no_ask_reads_the_host_again() {
        let daemon = FakeDaemon::shared();
        let (set, peer) = set_over(&daemon);
        let lab = host("lab");
        ask_thrice(&set, &lab).await;
        serve(&daemon, REINSTALLED);
        peer.frames.send(CHANGE.to_owned()).await.unwrap();
        until_idle().await;
        assert_eq!(
            set.ui_digest(&lab, "git").await.unwrap().as_deref(),
            Some("sha256:cd")
        );
        ask_thrice(&set, &lab).await;
        assert_eq!(contribution_reads(&daemon), 2);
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
        until_idle().await;
        assert_eq!(
            set.ui_digest(&lab, "git").await.unwrap().as_deref(),
            Some("sha256:cd")
        );
    }
}

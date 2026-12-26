use std::collections::HashMap;
use std::sync::{Arc, Mutex, PoisonError};

use daemonapi::Client;
use protocol::{DaemonTransport, HostId};

use crate::error::Result;
use crate::extensions::declaration::views::entry_view::EntryView;
use crate::extensions::runtime::follow::change_feed::changed::{Changed, Listeners};
use crate::extensions::runtime::host::host_extensions::HostExtensions;

pub struct HostExtensionSet {
    transport: Arc<dyn DaemonTransport>,
    hosts: Mutex<HashMap<HostId, Arc<HostExtensions>>>,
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
        Self {
            transport,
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
        let mut hosts = self.hosts.lock().unwrap_or_else(PoisonError::into_inner);
        let client = Client::new(Arc::clone(&self.transport), host.clone());
        let instance = hosts
            .entry(host.clone())
            .or_insert_with(|| Arc::new(HostExtensions::new(client, self.changed(host))));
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
        let extensions = self.on(host);
        let unread = extensions.held().is_unread();
        if unread {
            extensions.connect().await?;
        }
        Ok(digest_of(&extensions, extension))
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
    use crate::extensions::Change;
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
    fn serve(
        daemon: &FakeDaemon,
        contributions: &str,
    ) {
        daemon.ok("GET", "/v1/extensions/contributions", contributions);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
    }

    fn set_over(daemon: &Arc<FakeDaemon>) -> HostExtensionSet {
        serve(daemon, CONTRIBUTIONS);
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

    async fn change(
        set: &HostExtensionSet,
        host: &HostId,
    ) {
        let change = Change { id: "git".into() };
        set.on(host).hear(change).await.unwrap();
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
    async fn a_host_with_a_disabled_extension_marks_its_owner_off_on_the_slot() {
        let daemon = FakeDaemon::shared();
        let set = set_over(&daemon);
        daemon.ok(
            "GET",
            "/v1/extensions",
            r#"{"extensions":[{"id":"git","desired":"disabled","state":"off"}],"safeMode":{"active":false,"blamed":[]}}"#,
        );
        let followed = set.on(&host("lab"));
        followed.connect().await.unwrap();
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

    #[tokio::test]
    async fn listeners_hear_each_host_with_its_entries_on_connect_and_after_a_change() {
        let daemon = FakeDaemon::shared();
        let set = set_over(&daemon);
        let heard = Heard::default();
        let sink = Arc::clone(&heard);
        set.on_contributions(move |host, entries| record(&sink, host, entries));
        set.ui_digest(&host("lab"), "git").await.unwrap();
        serve(&daemon, REINSTALLED);
        change(&set, &host("lab")).await;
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
        let set = set_over(&daemon);
        let lab = host("lab");
        ask_thrice(&set, &lab).await;
        assert_eq!(contribution_reads(&daemon), 1);
    }

    #[tokio::test]
    async fn a_failed_first_read_is_made_again_on_the_next_ask() {
        let daemon = FakeDaemon::shared();
        let set = HostExtensionSet::new(Arc::<FakeDaemon>::clone(&daemon));
        let lab = host("lab");
        assert!(set.ui_digest(&lab, "git").await.is_err());
        serve(&daemon, CONTRIBUTIONS);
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

    #[tokio::test]
    async fn a_change_moves_the_digest_and_no_ask_reads_the_host_again() {
        let daemon = FakeDaemon::shared();
        let set = set_over(&daemon);
        let lab = host("lab");
        ask_thrice(&set, &lab).await;
        serve(&daemon, REINSTALLED);
        change(&set, &lab).await;
        assert_eq!(
            set.ui_digest(&lab, "git").await.unwrap().as_deref(),
            Some("sha256:cd")
        );
        ask_thrice(&set, &lab).await;
        assert_eq!(contribution_reads(&daemon), 2);
    }
}

use std::path::PathBuf;
use std::sync::Arc;

use protocol::HostId;

use crate::error::Error;
use crate::host::hosts::address::Endpoint;
use crate::host::hosts::known_host::KnownHost;
use crate::host::hosts::store::adapters::FileStorage;
use crate::host::hosts::store::ledger::Ledger;
use crate::host::hosts::store::roster::Roster;
use crate::host::hosts::store::storage::Storage;
use crate::host::hosts::target::check_registrable;
use crate::proxy::blocking::run_blocking;

#[derive(Debug, Default)]
pub struct HostRegistry {
    ledger: Ledger,
}

impl HostRegistry {
    #[must_use]
    pub fn in_memory() -> Self {
        Self::default()
    }

    pub fn open(path: impl Into<PathBuf>) -> Result<Self, Error> {
        Self::with_storage(Arc::new(FileStorage::new(path.into())))
    }

    pub(crate) fn with_storage(storage: Arc<dyn Storage>) -> Result<Self, Error> {
        Ok(Self {
            ledger: Ledger::open(storage)?,
        })
    }

    #[must_use]
    pub fn get(
        &self,
        host_id: &HostId,
    ) -> Option<Endpoint> {
        self.known(host_id).map(|host| host.endpoint().clone())
    }

    #[must_use]
    pub fn known(
        &self,
        host_id: &HostId,
    ) -> Option<KnownHost> {
        self.ledger.read().hosts.get(host_id).cloned()
    }

    pub(crate) fn entries(&self) -> Vec<(HostId, KnownHost)> {
        let held = self.ledger.read();
        let entry = |(id, host): (&HostId, &KnownHost)| (id.clone(), host.clone());
        held.hosts.iter().map(entry).collect()
    }

    #[must_use]
    pub fn list(&self) -> Vec<(HostId, Endpoint)> {
        self.entries()
            .into_iter()
            .map(|(id, host)| (id, host.endpoint().clone()))
            .collect()
    }

    pub async fn insert(
        self: &Arc<Self>,
        host_id: HostId,
        endpoint: Endpoint,
    ) -> Result<(), Error> {
        let registry = Arc::clone(self);
        run_blocking(move || registry.insert_blocking(host_id, endpoint)).await
    }

    pub(crate) async fn register(
        self: &Arc<Self>,
        host_id: HostId,
        host: KnownHost,
    ) -> Result<(), Error> {
        check_registrable(&host_id)?;
        let registry = Arc::clone(self);
        let put = move |roster: &mut Roster| drop(roster.hosts.insert(host_id, host));
        run_blocking(move || registry.ledger.change(put)).await
    }

    pub(crate) async fn put_first(
        self: &Arc<Self>,
        host_id: HostId,
        endpoint: Endpoint,
    ) -> Result<(), Error> {
        let registry = Arc::clone(self);
        let put = move |roster: &mut Roster| roster.put_first(&host_id, endpoint);
        run_blocking(move || registry.ledger.change(put)).await
    }

    pub async fn remove(
        self: &Arc<Self>,
        host_id: HostId,
    ) -> Result<(), Error> {
        let registry = Arc::clone(self);
        run_blocking(move || registry.remove_blocking(&host_id)).await
    }

    pub(crate) fn insert_blocking(
        &self,
        host_id: HostId,
        endpoint: Endpoint,
    ) -> Result<(), Error> {
        check_registrable(&host_id)?;
        self.ledger
            .change(|roster| roster.put_only_at(host_id, endpoint))
    }

    pub(crate) fn remove_blocking(
        &self,
        host_id: &HostId,
    ) -> Result<(), Error> {
        self.ledger.change(|roster| {
            roster.hosts.remove(host_id);
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::hosts::test_support::MemoryStorage;

    fn id(text: &str) -> HostId {
        HostId::new(text).unwrap()
    }

    fn at(text: &str) -> Endpoint {
        Endpoint::parse(text).unwrap()
    }

    #[test]
    fn insert_get_remove_round_trip() {
        let registry = HostRegistry::in_memory();
        registry
            .insert_blocking(id("host-1"), at("1.2.3.4:3737"))
            .unwrap();
        assert_eq!(registry.get(&id("host-1")), Some(at("1.2.3.4:3737")));
        registry.remove_blocking(&id("host-1")).unwrap();
        assert_eq!(registry.get(&id("host-1")), None);
        assert_eq!(registry.list().len(), 0);
    }

    const CASES: [&str; 2] = ["local", "localhost"];

    #[test]
    fn ids_the_router_would_send_to_the_local_daemon_are_refused() {
        let registry = HostRegistry::in_memory();
        for text in CASES {
            assert!(
                registry.insert_blocking(id(text), at("1.2.3.4:1")).is_err(),
                "{text}"
            );
        }
        assert_eq!(registry.list().len(), 0);
    }

    fn reopened(storage: &Arc<MemoryStorage>) -> HostRegistry {
        let shared: Arc<dyn Storage> = Arc::<MemoryStorage>::clone(storage);
        HostRegistry::with_storage(shared).unwrap()
    }

    #[test]
    fn hosts_survive_a_restart() {
        let storage = MemoryStorage::shared();
        let first = reopened(&storage);
        first
            .insert_blocking(id("host-2"), at("[::1]:4000"))
            .unwrap();
        first
            .insert_blocking(id("host-1"), at("a.example:3737"))
            .unwrap();
        first.remove_blocking(&id("host-2")).unwrap();

        let second = reopened(&storage);

        assert_eq!(second.list(), vec![(id("host-1"), at("a.example:3737"))]);
    }

    #[test]
    fn nothing_stored_is_an_empty_list() {
        assert_eq!(reopened(&MemoryStorage::shared()).list().len(), 0);
    }

    #[test]
    fn a_failed_write_leaves_the_list_as_it_was() {
        let storage = MemoryStorage::shared();
        let registry = reopened(&storage);
        storage.fail_writes();

        let result = registry.insert_blocking(id("host-1"), at("1.2.3.4:1"));

        assert!(matches!(result, Err(Error::HostsIo { .. })));
        assert_eq!(registry.list().len(), 0);
    }

    #[tokio::test]
    async fn the_async_writers_persist_through_the_blocking_pool() {
        let storage = MemoryStorage::shared();
        let registry = Arc::new(reopened(&storage));
        registry
            .insert(id("host-1"), at("1.2.3.4:1"))
            .await
            .unwrap();
        assert_eq!(reopened(&storage).list().len(), 1);
        registry.remove(id("host-1")).await.unwrap();
        assert_eq!(reopened(&storage).list().len(), 0);
    }

    #[test]
    #[ignore = "real-infra: asserts the 0600 and 0700 modes of a real file and directory"]
    fn a_file_registry_keeps_its_list_in_a_private_file_and_directory() {
        use std::os::unix::fs::PermissionsExt;
        use std::path::Path;

        let dir = tempfile::TempDir::new().unwrap();
        let path = dir.path().join("sub").join("hosts.json");
        HostRegistry::open(&path)
            .unwrap()
            .insert_blocking(id("host-1"), at("a.example:3737"))
            .unwrap();
        let mode = |p: &Path| std::fs::metadata(p).unwrap().permissions().mode() & 0o777;
        assert_eq!(mode(&path), 0o600, "file");
        assert_eq!(mode(path.parent().unwrap()), 0o700, "directory");
        assert_eq!(HostRegistry::open(&path).unwrap().list().len(), 1);
    }

    fn studio() -> KnownHost {
        KnownHost::new(
            at("studio.local:3737"),
            vec![at("100.64.0.7:3737")],
            Some("Studio Mac".into()),
        )
    }

    #[tokio::test]
    async fn the_address_that_answered_is_first_after_a_restart_and_the_name_stays() {
        let storage = MemoryStorage::shared();
        let registry = Arc::new(reopened(&storage));
        registry.register(id("host-1"), studio()).await.unwrap();
        registry
            .put_first(id("host-1"), at("100.64.0.7:3737"))
            .await
            .unwrap();
        let host = reopened(&storage).known(&id("host-1")).unwrap();
        assert_eq!(host.endpoint(), &at("100.64.0.7:3737"));
        assert_eq!(host.others(), [at("studio.local:3737")]);
        assert_eq!(host.name(), Some("Studio Mac"));
    }

    #[tokio::test]
    async fn an_answer_from_a_host_that_was_removed_does_not_bring_it_back() {
        let registry = Arc::new(HostRegistry::in_memory());
        registry
            .put_first(id("host-1"), at("1.2.3.4:1"))
            .await
            .unwrap();
        assert_eq!(registry.known(&id("host-1")), None);
    }
}

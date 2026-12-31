use protocol::HostId;
use transport::HostRegistry;

use crate::error::{Error, Result};
use crate::model::live::Note;
use crate::store::Store;

impl Store {
    pub fn adopt(
        &self,
        host: &HostId,
        registry: &HostRegistry,
        client_id: String,
    ) -> Result<()> {
        let known = registry.known(host);
        let known = known.ok_or_else(|| Error::Stream(format!("{host} is not paired")))?;
        let spec = self.desk.spec(registry, (host, known.endpoint().clone()));
        let known = self.desk.notes.get(&spec.id).unwrap_or_default();
        let note = Note { client_id, ..known };
        self.desk.notes.put(&spec.id, note)?;
        if self.fleet.follows(&spec.id) {
            self.fleet.redial(&spec.id);
            return Ok(());
        }
        self.fleet.follow(spec, &self.desk.extensions)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use sidebar::HostChoice as _;
    use transport::Endpoint;

    use super::*;
    use crate::model::live::Follower;
    use crate::test_support::local_store;

    fn names(store: &Store) -> Vec<String> {
        let hosts = store.view(Follower::MAIN).hosts().into_iter();
        hosts.map(|host| host.name).collect()
    }

    fn kept_key(store: &Store) -> String {
        store.desk.notes.get("studio").unwrap().client_id
    }

    #[tokio::test]
    async fn a_host_that_was_paired_is_followed_once_and_keeps_its_newest_key() {
        let (store, registry) = (local_store(1), Arc::new(HostRegistry::in_memory()));
        let studio = HostId::new("studio").unwrap();
        let refused = store.adopt(&studio, &registry, "c0".to_owned());
        assert!(refused.is_err(), "it is not paired yet");
        let endpoint = Endpoint::parse("studio.local:3737").unwrap();
        registry.insert(studio.clone(), endpoint).await.unwrap();
        store.adopt(&studio, &registry, "c1".to_owned()).unwrap();
        assert_eq!(kept_key(&store), "c1");
        store.adopt(&studio, &registry, "c2".to_owned()).unwrap();
        assert_eq!(kept_key(&store), "c2");
        assert_eq!(names(&store), ["This computer", "studio.local:3737"]);
        let noted = store.desk.notes.get("studio").unwrap().name;
        assert_eq!(noted, "", "an address is no name to keep");
    }
}

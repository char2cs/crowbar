use std::path::Path;
use std::sync::Arc;

use protocol::{DaemonTransport, HostId};
use transport::{Endpoint, HostRegistry, TokenStore};

use crate::error::Result;
use crate::extensions::HostExtensionSet;
use crate::model::live::HostSpec;
use crate::model::live::fleet::host_desk::HostDesk;
use crate::model::live::fleet::host_desk::book::transport_book::TransportBook;
use crate::model::live::fleet::host_desk::host_notes::HostNotes;

const NOTES_FILE: &str = "host-notes.json";

impl HostDesk {
    pub fn open(
        directory: &Path,
        (registry, tokens): (&Arc<HostRegistry>, Arc<dyn TokenStore>),
        transport: &Arc<dyn DaemonTransport>,
    ) -> Result<Self> {
        let notes = HostNotes::open(directory.join(NOTES_FILE))?;
        Ok(Self {
            book: Arc::new(TransportBook::new(Arc::clone(registry), tokens)),
            notes: Arc::new(notes),
            extensions: Arc::new(HostExtensionSet::new(Arc::clone(transport))),
        })
    }

    #[must_use]
    pub fn paired(
        &self,
        registry: &HostRegistry,
    ) -> Vec<HostSpec> {
        let paired = registry.list().into_iter();
        paired
            .map(|(id, endpoint)| self.spec(registry, (&id, endpoint)))
            .collect()
    }

    pub(crate) fn spec(
        &self,
        registry: &HostRegistry,
        (id, endpoint): (&HostId, Endpoint),
    ) -> HostSpec {
        let noted = self.notes.get(id.as_str()).map(|note| note.name);
        let noted = noted.filter(|name| !name.is_empty() && name != id.as_str());
        let told = || registry.known(id)?.name().map(str::to_owned);
        let endpoint: String = endpoint.into();
        HostSpec {
            id: id.as_str().to_owned(),
            name: noted.or_else(told).unwrap_or_else(|| endpoint.clone()),
            endpoint: Some(endpoint),
        }
    }
}

#[cfg(test)]
mod tests {
    use transport::MemoryTokenStore;

    use super::*;
    use crate::model::live::Note;
    use crate::test_support::{FakeDaemon, FakeFiles};

    async fn registry_of(hosts: [(&str, &str); 3]) -> Arc<HostRegistry> {
        let registry = Arc::new(HostRegistry::in_memory());
        for (id, endpoint) in hosts {
            let (id, endpoint) = (HostId::new(id), Endpoint::parse(endpoint));
            let kept = registry.insert(id.unwrap(), endpoint.unwrap());
            kept.await.unwrap();
        }
        registry
    }

    fn named(name: &str) -> Note {
        Note {
            name: name.to_owned(),
            ..Note::default()
        }
    }

    #[tokio::test]
    async fn a_paired_host_goes_by_its_note_and_else_by_its_address() {
        let registry = registry_of([("h1", "one:1"), ("h2", "two:2"), ("h3", "three:3")]).await;
        let tokens = Arc::new(MemoryTokenStore::default());
        let transport: Arc<dyn DaemonTransport> = FakeDaemon::shared();
        let files = Arc::new(FakeFiles::default());
        let notes = HostNotes::open_on("/state/notes.json".into(), files).unwrap();
        let desk = HostDesk {
            book: Arc::new(TransportBook::new(Arc::clone(&registry), tokens)),
            notes: Arc::new(notes),
            extensions: Arc::new(HostExtensionSet::new(transport)),
        };
        desk.notes.put("h1", named("Studio")).unwrap();
        desk.notes.put("h3", named("h3")).unwrap();
        let shown: Vec<_> = desk
            .paired(&registry)
            .into_iter()
            .map(|host| host.name)
            .collect();
        assert_eq!(shown, ["Studio", "two:2", "three:3"]);
    }
}

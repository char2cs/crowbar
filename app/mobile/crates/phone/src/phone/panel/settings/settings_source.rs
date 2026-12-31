use std::rc::Rc;

use settings::{Backend, RecordBackend, Schema, schema_with_extensions};
use store::SettingsAdapter;

#[derive(Clone)]
pub struct SettingsSource {
    pub settings: Rc<dyn Backend>,
    pub records: Rc<dyn RecordBackend>,
    pub schema: Rc<dyn Fn() -> Result<Schema, settings::Error>>,
}

impl From<SettingsAdapter> for SettingsSource {
    fn from(adapter: SettingsAdapter) -> Self {
        let shared = Rc::new(adapter.clone());
        Self {
            settings: Rc::clone(&shared) as _,
            records: shared,
            schema: Rc::new(move || schema_with_extensions(&adapter.extension_specs())),
        }
    }
}

impl std::fmt::Debug for SettingsSource {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("SettingsSource")
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::sync::Arc;

    use settings::{HOST_RECORDS, Records};
    use transport::{HostRegistry, MemoryTokenStore, TokenStore};

    use super::*;
    use crate::phone::link::connection::Connection;
    use crate::phone::link::inbox::Inbox;

    const HOME: &str = "/nonexistent-crowbar-home";

    #[test]
    fn a_connection_fills_the_settings() {
        let registry = Arc::new(HostRegistry::in_memory());
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let ends = (&registry, &tokens);
        let connection = Connection::start(Path::new(HOME), ends, &Inbox::default()).unwrap();
        let source = SettingsSource::from(connection.settings());
        assert!((source.schema)().is_ok());
        let hosts = source.records.records(HOST_RECORDS);
        assert!(matches!(hosts, Records::Ready(hosts) if hosts.is_empty()));
    }
}

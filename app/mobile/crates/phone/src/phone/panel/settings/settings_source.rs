use std::rc::Rc;

use gpui::SvgRenderer;
use settings::{Backend, RecordBackend, Schema, schema_with_extensions};
use store::SettingsAdapter;

#[derive(Clone)]
pub struct SettingsSource {
    pub settings: Rc<dyn Backend>,
    pub records: Rc<dyn RecordBackend>,
    pub schema: Rc<dyn Fn() -> Result<Schema, settings::Error>>,
    pub renderer: SvgRenderer,
}

impl SettingsSource {
    pub fn new(
        adapter: SettingsAdapter,
        renderer: SvgRenderer,
    ) -> Self {
        let shared = Rc::new(adapter.clone());
        Self {
            settings: Rc::clone(&shared) as _,
            records: shared,
            schema: Rc::new(move || schema_with_extensions(&adapter.extension_specs())),
            renderer,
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
    use crate::phone::panel::settings::test_support::Room;
    use crate::phone::shown::test_support::linked::started;

    const HOME: &str = "/nonexistent-crowbar-home";

    #[test]
    fn a_connection_fills_the_settings() {
        let registry = Arc::new(HostRegistry::in_memory());
        let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
        let ends = (&registry, &tokens);
        let own = (&Inbox::default(), store::SystemFonts::default());
        let connection = Connection::start(Path::new(HOME), ends, own).unwrap();
        let source = SettingsSource::new(connection.settings(), SvgRenderer::new(Arc::new(())));
        assert!((source.schema)().is_ok());
        let hosts = source.records.records(HOST_RECORDS);
        assert!(matches!(hosts, Records::Ready(hosts) if hosts.is_empty()));
    }

    #[test]
    fn each_paired_computer_is_on_the_page_of_hosts_with_what_can_be_done_with_it() {
        let connection = started(&["laptop", "studio"]);
        let source = SettingsSource::new(connection.settings(), SvgRenderer::new(Arc::new(())));
        let mut room = Room::open_from(source);
        room.press("root:host/open");
        let rows = room.rows();
        let found: Vec<_> = rows
            .iter()
            .map(|row| (row.id.as_str(), row.menu.is_empty()))
            .collect();
        assert_eq!(found, [("hosts:laptop", false), ("hosts:studio", false)]);
    }
}

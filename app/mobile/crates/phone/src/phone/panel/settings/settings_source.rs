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
    use sheet::Control;
    use transport::{HostRegistry, MemoryTokenStore, TokenStore};

    use super::*;
    use crate::phone::link::connection::Connection;
    use crate::phone::link::inbox::Inbox;
    use crate::phone::panel::host::host_panel::HostPanel;
    use crate::phone::panel::settings::test_support::Room;
    use crate::phone::shown::test_support::linked::started;
    use crate::phone::shown::test_support::spoken::Spoken;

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
    fn each_paired_computer_has_a_menu_and_can_be_chosen_for_the_engine() {
        let connection = started(&["laptop", "studio"]);
        let source = SettingsSource::new(connection.settings(), SvgRenderer::new(Arc::new(())));
        let panel = HostPanel::new(Rc::clone(&source.records), Rc::new(Spoken::default()));
        for host in ["laptop", "studio"] {
            assert!(panel.menu(host).is_some(), "{host}");
        }
        let mut sections = Room::open_from(source).page().sections.into_iter();
        let chooser = sections.find_map(|section| section.chooser);
        let Some(Control::Select { choices, .. }) = chooser else {
            panic!("a chooser: {chooser:?}");
        };
        assert_eq!(choices.len(), 2);
    }
}

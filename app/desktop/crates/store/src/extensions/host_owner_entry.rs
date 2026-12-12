use crate::extensions::entry_view::EntryView;
use crate::extensions::host_extensions::HostExtensions;

impl HostExtensions {
    pub(super) fn enabled_entry(
        &self,
        owner: &str,
    ) -> Option<EntryView> {
        let registry = self.held();
        let enabled = registry
            .rows()
            .iter()
            .any(|row| row.id == owner && row.enabled());
        let entries = registry.entries();
        let found = entries.iter().find(|entry| entry.id == owner);
        found.filter(|_| enabled).cloned()
    }
}

use settings::{
    Card, CardSource, Error, PermissionSheet, RecordBackend, RecordCommand, Records, Review,
    ReviewPurpose,
};

use crate::store::settings_core::access::settings_adapter::SettingsAdapter;

impl RecordBackend for SettingsAdapter {
    fn records(
        &self,
        source: &str,
    ) -> Records {
        self.core.records(source)
    }

    fn review(
        &self,
        extension: &str,
        purpose: ReviewPurpose,
    ) -> Option<Review> {
        self.core.extension_review(extension, purpose)
    }

    fn permissions(
        &self,
        extension: &str,
    ) -> Option<PermissionSheet> {
        self.core.extension_permissions(extension)
    }

    fn cards(
        &self,
        source: &CardSource,
    ) -> Vec<Card> {
        self.core.cards(source)
    }

    fn apply(
        &self,
        source: &str,
        record: &str,
        command: RecordCommand,
    ) -> Result<(), Error> {
        self.core.apply(source, record, command)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::SettingsRig;

    #[tokio::test]
    async fn the_adapter_serves_the_cores_lists_and_commands() {
        let rig = SettingsRig::open(&[]);
        let adapter = SettingsAdapter::new(std::sync::Arc::clone(&rig.core));
        assert!(matches!(adapter.records("hosts"), Records::Ready(list) if list.len() == 1));
        let refreshed = adapter.apply("hosts", "local", RecordCommand::Refresh);
        assert!(refreshed.is_ok());
        assert_eq!(adapter.review("dw", ReviewPurpose::TurnOn), None);
        assert_eq!(adapter.permissions("dw"), None);
        let unknown = CardSource::Extension("dw".to_owned());
        assert_eq!(adapter.cards(&unknown), []);
    }
}

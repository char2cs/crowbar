use crate::extensions::declaration::views::entry_view::EntryView;
use crate::extensions::runtime::host::host_extensions::HostExtensions;

impl HostExtensions {
    pub(in crate::model::extensions) fn enabled_entry(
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

#[cfg(test)]
mod tests {

    const RECORDS: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"git","desired":"enabled","state":"running","version":"1.0.0"},"#,
        r#"{"id":"dw","desired":"disabled","state":"off","version":"0.9.0"}"#,
        r#"],"safeMode":{"active":false,"blamed":[]}}"#,
    );

    #[tokio::test]
    async fn only_an_enabled_extension_the_daemon_declares_is_an_owner_entry() {
        let extensions =
            crate::test_support::host_over(r#"{"extensions":[{"id":"git"},{"id":"dw"}]}"#, RECORDS);
        assert_eq!(extensions.enabled_entry("git"), None);
        extensions.connect().await.unwrap();
        let found = ["git", "dw", "nobody"].map(|owner| extensions.enabled_entry(owner));
        let ids = found.map(|entry| entry.map(|entry| entry.id));
        assert_eq!(ids, [Some("git".to_owned()), None, None]);
    }
}

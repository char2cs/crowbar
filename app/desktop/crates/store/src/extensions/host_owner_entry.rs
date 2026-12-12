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

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::{Client, FakeDaemon};
    use protocol::{DaemonTransport, HostId};

    use super::*;

    const RECORDS: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"git","desired":"enabled","state":"running","version":"1.0.0"},"#,
        r#"{"id":"dw","desired":"disabled","state":"off","version":"0.9.0"}"#,
        r#"],"safeMode":{"active":false,"blamed":[]}}"#,
    );

    #[tokio::test]
    async fn only_an_enabled_extension_the_daemon_declares_is_an_owner_entry() {
        let daemon = FakeDaemon::shared();
        daemon.ok(
            "GET",
            "/v1/extensions/contributions",
            r#"{"extensions":[{"id":"git"},{"id":"dw"}]}"#,
        );
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let extensions = HostExtensions::new(
            Client::new(transport, HostId::new("local").unwrap()),
            crate::extensions::changed::Changed::new(|_| ()),
        );
        assert_eq!(extensions.enabled_entry("git"), None);
        extensions.connect().await.unwrap();
        let found = ["git", "dw", "nobody"].map(|owner| extensions.enabled_entry(owner));
        let ids = found.map(|entry| entry.map(|entry| entry.id));
        assert_eq!(ids, [Some("git".to_owned()), None, None]);
    }
}

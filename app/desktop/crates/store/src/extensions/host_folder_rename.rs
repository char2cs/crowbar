use crate::extensions::host_extensions::HostExtensions;

impl HostExtensions {
    pub fn folder_rename(
        &self,
        owner: &str,
    ) -> Option<String> {
        self.enabled_entry(owner)?.folders.rename
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::{Client, FakeDaemon};
    use protocol::{DaemonTransport, HostId};
    use serde_json::json;

    use super::*;

    const RECORDS: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"git","desired":"enabled","state":"running","version":"1.0.0"},"#,
        r#"{"id":"dw","desired":"disabled","state":"off","version":"0.9.0"}"#,
        r#"],"safeMode":{"active":false,"blamed":[]}}"#,
    );

    #[tokio::test]
    async fn only_an_enabled_owner_that_declares_a_rename_action_takes_the_rename() {
        let daemon = FakeDaemon::shared();
        let contributions = json!({"extensions": [
            {"id": "git", "folders": {"owner": true, "rename": "git.rename"}},
            {"id": "dw", "folders": {"owner": true, "rename": "dw.rename"}}
        ]})
        .to_string();
        daemon.ok("GET", "/v1/extensions/contributions", &contributions);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let extensions = HostExtensions::new(
            Client::new(transport, HostId::new("local").unwrap()),
            crate::extensions::changed::Changed::new(|_| ()),
        );
        extensions.connect().await.unwrap();
        assert_eq!(
            extensions.folder_rename("git").as_deref(),
            Some("git.rename")
        );
        assert_eq!(extensions.folder_rename("dw"), None);
        assert_eq!(extensions.folder_rename("nobody"), None);
    }
}

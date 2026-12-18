use crate::extensions::runtime::host::host_extensions::HostExtensions;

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
    use serde_json::json;

    const RECORDS: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"git","desired":"enabled","state":"running","version":"1.0.0"},"#,
        r#"{"id":"dw","desired":"disabled","state":"off","version":"0.9.0"}"#,
        r#"],"safeMode":{"active":false,"blamed":[]}}"#,
    );

    #[tokio::test]
    async fn only_an_enabled_owner_that_declares_a_rename_action_takes_the_rename() {
        let contributions = json!({"extensions": [
            {"id": "git", "folders": {"owner": true, "rename": "git.rename"}},
            {"id": "dw", "folders": {"owner": true, "rename": "dw.rename"}}
        ]})
        .to_string();
        let extensions = crate::test_support::connected(&contributions, RECORDS).await;
        assert_eq!(
            extensions.folder_rename("git").as_deref(),
            Some("git.rename")
        );
        assert_eq!(extensions.folder_rename("dw"), None);
        assert_eq!(extensions.folder_rename("nobody"), None);
    }
}

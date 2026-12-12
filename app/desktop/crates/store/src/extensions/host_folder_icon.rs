use sidebar::{FolderIcon, IconSource};

use crate::extensions::entry_view::EntryView;
use crate::extensions::host_extensions::HostExtensions;

impl HostExtensions {
    pub fn folder_icon(
        &self,
        owner: &str,
    ) -> Option<FolderIcon> {
        icon_of(&self.enabled_entry(owner)?)
    }
}

fn icon_of(entry: &EntryView) -> Option<FolderIcon> {
    let action = entry.folders.icon.clone()?;
    let sources = entry.folders.icon_sources.iter().map(|source| IconSource {
        id: source.id.clone(),
        label: source.label.clone(),
        icon: source.icon.clone(),
    });
    Some(FolderIcon {
        extension: entry.id.clone(),
        action,
        sources: sources.collect(),
    })
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::{Client, FakeDaemon};
    use protocol::{DaemonTransport, HostId};
    use serde_json::{Value, json};

    use super::*;

    const RECORDS: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"git","desired":"enabled","state":"running","version":"1.0.0"},"#,
        r#"{"id":"dw","desired":"disabled","state":"off","version":"0.9.0"},"#,
        r#"{"id":"plain","desired":"enabled","state":"running","version":"1.0.0"}"#,
        r#"],"safeMode":{"active":false,"blamed":[]}}"#,
    );

    fn declaring(id: &str) -> Value {
        let sources = json!([{"id": "forge", "label": "GitHub", "icon": "star"}]);
        let icon = format!("{id}.change-icon");
        let folders = json!({"owner": true, "icon": icon, "iconSources": sources});
        json!({"id": id, "name": id, "folders": folders})
    }

    async fn connected() -> HostExtensions {
        let daemon = FakeDaemon::shared();
        let contributions =
            json!({"extensions": [declaring("git"), declaring("dw"), {"id": "plain"}]}).to_string();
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
        extensions
    }

    #[tokio::test]
    async fn only_an_enabled_owner_declaring_an_icon_action_offers_the_editor_with_its_sources() {
        let extensions = connected().await;
        let git = extensions.folder_icon("git").unwrap();
        assert_eq!(
            (git.extension.as_str(), git.action.as_str()),
            ("git", "git.change-icon")
        );
        assert_eq!(
            git.sources,
            [IconSource {
                id: "forge".into(),
                label: "GitHub".into(),
                icon: "star".into()
            }]
        );
        let others = ["dw", "plain", "nobody"].map(|owner| extensions.folder_icon(owner));
        assert_eq!(others, [None, None, None]);
    }
}

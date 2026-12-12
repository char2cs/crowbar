use slotview::{Action, SpaceAction};

use crate::extensions::entry_view::EntryView;
use crate::extensions::host_extensions::HostExtensions;

impl HostExtensions {
    pub fn row_actions(&self) -> Vec<Action> {
        let registry = self.held();
        let rows = registry.rows();
        let enabled = |entry: &EntryView| {
            let row = rows.iter().find(|row| row.id == entry.id && row.enabled());
            row.map_or_else(Vec::new, |row| entry.row_items(&row.name))
        };
        registry.entries().iter().flat_map(enabled).collect()
    }

    pub fn space_items(&self) -> Vec<SpaceAction> {
        let registry = self.held();
        let rows = registry.rows();
        let enabled = |entry: &EntryView| {
            let row = rows.iter().find(|row| row.id == entry.id && row.enabled());
            row.map_or_else(Vec::new, |row| entry.space_items(&row.name))
        };
        registry.entries().iter().flat_map(enabled).collect()
    }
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
        r#"{"id":"dw","desired":"disabled","state":"off","version":"0.9.0"}"#,
        r#"],"safeMode":{"active":false,"blamed":[]}}"#,
    );

    fn declaring(id: &str) -> Value {
        json!({"id": id, "name": id, "actions": [
            {"id": format!("{id}.add"), "surface": "space", "placement": "menu", "on": "always", "label": "Add"},
            {"id": format!("{id}.row"), "surface": "row", "placement": "menu", "on": "always", "label": "Row"}
        ]})
    }

    #[tokio::test]
    async fn only_enabled_extensions_offer_their_space_items() {
        let daemon = FakeDaemon::shared();
        let contributions = json!({"extensions": [declaring("git"), declaring("dw")]}).to_string();
        daemon.ok("GET", "/v1/extensions/contributions", &contributions);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let extensions = HostExtensions::new(
            Client::new(transport, HostId::new("local").unwrap()),
            crate::extensions::changed::Changed::new(|_| ()),
        );
        assert_eq!(extensions.space_items(), []);
        assert_eq!(extensions.row_actions(), []);
        extensions.connect().await.unwrap();
        let shown: Vec<(String, String)> = extensions
            .space_items()
            .into_iter()
            .map(|item| (item.action.id, item.action.extension_name))
            .collect();
        assert_eq!(shown, [("git.add".to_owned(), "git".to_owned())]);
        let rows: Vec<(String, String)> = extensions
            .row_actions()
            .into_iter()
            .map(|action| (action.id, action.extension))
            .collect();
        assert_eq!(rows, [("git.row".to_owned(), "git".to_owned())]);
    }
}

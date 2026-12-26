use daemonapi::Client;

use crate::error::Result;
use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::views::placement::contributions_view::ContributionsView;
use crate::extensions::declaration::views::settings_page::list_view::ListView;
use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::declaration::views::settings_page::safe_mode_view::SafeModeView;
use crate::extensions::declaration::views::settings_page::setting_view::SettingView;

pub(crate) const CONTRIBUTIONS_PATH: &str = "/v1/extensions/contributions";
pub(crate) const RECORDS_PATH: &str = "/v1/extensions";
pub(crate) const GRANTS_PATH: &str = "/v1/permissions";
pub(crate) const SETTINGS_PATH: &str = "/v1/settings";

#[derive(Debug)]
pub(crate) struct Snapshot {
    pub(crate) contributions: ContributionsView,
    pub(crate) records: Vec<RecordView>,
    pub(crate) safe_mode: SafeModeView,
    pub(crate) grants: Vec<GrantView>,
    pub(crate) settings: Vec<SettingView>,
}

impl Snapshot {
    pub(crate) async fn read(client: &Client) -> Result<Self> {
        let list: ListView = client.read(RECORDS_PATH).await?;
        Ok(Self {
            contributions: client.read(CONTRIBUTIONS_PATH).await?,
            records: list.extensions,
            safe_mode: list.safe_mode,
            grants: client.read(GRANTS_PATH).await?,
            settings: client.read(SETTINGS_PATH).await?,
        })
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::FakeDaemon;
    use protocol::{DaemonTransport, HostId};

    use super::*;

    #[tokio::test]
    async fn reading_asks_for_the_contributions_the_records_and_the_grants() {
        let daemon = FakeDaemon::shared();
        daemon.ok("GET", CONTRIBUTIONS_PATH, r#"{"extensions":[]}"#);
        daemon.ok(
            "GET",
            RECORDS_PATH,
            r#"{"extensions":[{"id":"git","desired":"enabled","state":"idle"}],"safeMode":{"active":true,"blamed":["git"]}}"#,
        );
        daemon.ok("GET", GRANTS_PATH, "[]");
        daemon.ok("GET", SETTINGS_PATH, r#"[{"key":"git.x","value":"1"}]"#);
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let client = Client::new(transport, HostId::new("local").unwrap());
        let snapshot = Snapshot::read(&client).await.unwrap();
        assert_eq!(snapshot.contributions.extensions.len(), 0);
        assert_eq!(snapshot.records.len(), 1);
        assert!(snapshot.safe_mode.active);
        assert_eq!(snapshot.grants.len(), 0);
        assert_eq!(snapshot.settings.len(), 1);
    }
}

use settings::{Card, PermissionSheet, Review, ReviewPurpose};

use crate::extensions::declaration::settings_lists;
use crate::extensions::{HostExtensions, Row};
use crate::store::settings_core::SettingsCore;

impl SettingsCore {
    pub(crate) fn extension_cards(
        &self,
        id: &str,
    ) -> Vec<Card> {
        let row = self.host_extensions().and_then(|held| listed(&held, id));
        row.map_or_default(|row| settings_lists::cards(&row))
    }

    pub(crate) fn extension_permissions(
        &self,
        id: &str,
    ) -> Option<PermissionSheet> {
        let row = listed(self.host_extensions()?.as_ref(), id)?;
        Some(settings_lists::permissions(&row))
    }

    pub(crate) fn extension_review(
        &self,
        id: &str,
        purpose: ReviewPurpose,
    ) -> Option<Review> {
        let extensions = self.host_extensions()?;
        let remote = self.hub.read(|state| {
            let slot = state.engine_slot()?;
            slot.spec.endpoint.as_ref()?;
            Some(slot.spec.name.clone())
        });
        extensions.review(id, purpose, remote.as_deref())
    }
}

pub(super) fn listed(
    extensions: &HostExtensions,
    id: &str,
) -> Option<Row> {
    let mut rows = extensions.rows().into_iter();
    rows.find(|row| row.id == id)
}

#[cfg(test)]
mod tests {
    use crate::store::settings_core::extension_sources::tests::{
        CONTRIBUTIONS, rig_holding, standing,
    };
    use crate::test_support::SettingsRig;

    fn first_title(
        rig: &SettingsRig,
        source: &str,
    ) -> Option<String> {
        let settings::Records::Ready(all) = rig.core.extension_records(source)? else {
            return Some("unread".to_owned());
        };
        all.first().map(|record| record.title().to_owned())
    }

    #[tokio::test]
    async fn an_extension_page_gets_its_records_its_cards_and_its_permissions() {
        const GIT: &str = r#"{"extensions":[{"id":"git","name":"Git","bundled":true,"desired":"enabled","state":"running","version":"1.0.0","author":"Crowbar","description":"Branches.","tools":[{"name":"run"}],"facts":{"title":"Programs","rows":[{"label":"One","value":"1"}]}}],"safeMode":{"active":false,"blamed":[]}}"#;
        const GRANTS: &str =
            r#"[{"extension":"git","capability":"mcp","state":"approved","basis":"install"}]"#;
        let rig = rig_holding("[]").await;
        rig.extensions.ok("GET", "/v1/permissions", GRANTS);
        standing(&rig, (GIT, CONTRIBUTIONS)).await;
        let sources = [
            "extension-approval:git",
            "extension-approval:gone",
            "extension-notices:gone",
            "extension-uninstall:git",
        ];
        let said = |title: &str| Some(title.to_owned());
        assert_eq!(
            sources.map(|source| first_title(&rig, source)),
            [said("1 approved"), None, said("Not installed."), None]
        );
        let cards = rig.core.extension_cards("git");
        let cards: Vec<&str> = cards.iter().map(settings::Card::title).collect();
        assert_eq!(cards, ["Activity", "Programs", "About"]);
        let sheet = rig.core.extension_permissions("git").unwrap();
        assert_eq!((sheet.name.as_str(), sheet.permissions.len()), ("Git", 1));
        assert_eq!(rig.core.extension_permissions("gone"), None);
    }
}

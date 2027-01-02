use std::sync::Arc;

use settings::Error;

use crate::model::live::{Asked, Outcome, Provider, id_words};
use crate::store::settings_core::agents::descriptor::descriptors;
use crate::store::settings_core::devices::engine_target::EngineTarget;
use crate::store::settings_core::{AGENTS, SettingsCore, locked};

impl SettingsCore {
    pub(crate) fn remove_agent(
        self: &Arc<Self>,
        id: &str,
    ) -> Result<(), Error> {
        let target = self
            .engine_target()
            .ok_or_else(|| Error::Unavailable("that host is gone".to_owned()))?;
        let core = Arc::clone(self);
        let id = id.to_owned();
        self.handle
            .spawn(async move { core.delete_descriptor(&target, &id).await });
        Ok(())
    }

    async fn delete_descriptor(
        &self,
        target: &EngineTarget,
        id: &str,
    ) {
        match descriptors::remove(&target.client, id).await {
            Ok(()) => self.agents_saved(),
            Err(error) if error.answer_lost() => return self.read_agents_anew(target).await,
            Err(error) => self.removal_refused((target, id), &error),
        }
        self.read_agents(target).await;
        self.read_descriptors(target).await;
    }

    fn removal_refused(
        &self,
        (target, id): (&EngineTarget, &str),
        error: &crate::error::Error,
    ) {
        tracing::warn!(%error, "an agent was not removed");
        let refused = Outcome::Refused {
            title: format!("Couldn't remove {}", self.agent_name(id)),
            reason: error.reason(),
        };
        self.answer_from(target, Asked::record(AGENTS, id), refused);
    }

    fn agent_name(
        &self,
        id: &str,
    ) -> String {
        let agents = locked(&self.agents);
        let known = agents.ready().map_or_default(Vec::as_slice);
        let agent = known.iter().find(|provider| provider.id == id);
        agent.map_or_else(|| id_words(id), Provider::name)
    }
}

#[cfg(test)]
mod tests {
    use settings::{Change, Confirm, RecordCommand, Records};

    use super::*;
    use crate::test_support::SettingsRig;

    const PROVIDERS: &str = "/v1/providers";
    const DESCRIPTORS: &str = "/v1/providers/descriptors";
    const MINE: &str = "/v1/providers/descriptors/mine";
    const BEFORE: &str =
        r#"[{"id":"a","enabled":true},{"id":"mine","displayName":"In-house agent","custom":true}]"#;
    const REPORTS: &str = r#"[{"id":"a"},{"id":"mine","custom":true}]"#;

    async fn opened() -> SettingsRig {
        let rig = SettingsRig::open(&[("GET", PROVIDERS, BEFORE), ("GET", DESCRIPTORS, REPORTS)]);
        rig.changes_until(checked).await;
        rig
    }

    fn checked(changes: &[Change]) -> bool {
        changes.contains(&Change::Records("descriptors".into()))
    }

    fn remove(rig: &SettingsRig) {
        let command = RecordCommand::Run {
            action: "remove".into(),
        };
        rig.core.apply("agents", "mine", command).unwrap();
    }

    fn question(rig: &SettingsRig) -> Option<Confirm> {
        let Records::Ready(listed) = rig.core.records("agents") else {
            return None;
        };
        let mine = listed.iter().find(|record| record.id() == "mine")?;
        mine.offered_action()?.confirmation().cloned()
    }

    fn ids(rig: &SettingsRig) -> Vec<String> {
        let Records::Ready(listed) = rig.core.records("agents") else {
            return Vec::new();
        };
        listed.iter().map(|record| record.id().to_owned()).collect()
    }

    #[tokio::test]
    async fn a_removed_agent_leaves_the_list_and_its_card_once_the_daemon_dropped_it() {
        let rig = opened().await;
        assert_eq!(ids(&rig), ["a", "mine"]);
        let here = Confirm::new(
            "Remove In-house agent?",
            "Its descriptor is deleted from this computer. The CLI itself stays installed. Chats that used it stay readable, but can't continue.",
            "Remove",
        );
        assert_eq!(question(&rig), Some(here));
        rig.daemon.answer(("DELETE", MINE), 204, "");
        rig.daemon
            .ok("GET", PROVIDERS, r#"[{"id":"a","enabled":true}]"#);
        rig.daemon.ok("GET", DESCRIPTORS, r#"[{"id":"a"}]"#);
        remove(&rig);
        rig.changes_until(checked).await;
        assert_eq!(ids(&rig), ["a"]);
        let cards = rig.core.cards(&settings::CardSource::Agents);
        let counts: Vec<usize> = cards.iter().map(|card| card.facts().len()).collect();
        assert_eq!(counts, [1, 1]);
        assert_eq!(rig.core.agents_revision(), 1);
        assert_eq!(rig.told.lock().unwrap().len(), 0);
    }

    #[tokio::test]
    async fn a_refused_removal_is_told_in_the_daemon_s_words_and_the_agent_stays() {
        let rig = opened().await;
        let refusal = r#"{"success":false,"error":"a chat is still running on it"}"#;
        rig.daemon.answer(("DELETE", MINE), 409, refusal);
        remove(&rig);
        rig.changes_until(checked).await;
        let asked = Asked::record(AGENTS, "mine");
        let refused = Outcome::Refused {
            title: "Couldn't remove In-house agent".into(),
            reason: "a chat is still running on it".into(),
        };
        assert_eq!(*rig.told.lock().unwrap(), [refused.answering(asked)]);
        assert_eq!(ids(&rig), ["a", "mine"]);
        assert_eq!(rig.core.agents_revision(), 0, "nothing changed");
    }
}

use std::sync::Arc;

use crate::model::live::{Asked, OutcomeSink};
use crate::model::sidebar::plan::{agent, execution::runner};
use settings::{Error, RecordCommand, Records};

use crate::store::settings_core::agents::records::REMOVE;
use crate::store::settings_core::devices::device::{self, REVOKE_DEVICE};
use crate::store::settings_core::storage::records::live_hosts;
use crate::store::settings_core::storage::records::live_records::{self, KILL};
use crate::store::settings_core::{AGENTS, HOSTS, SESSIONS, SettingsCore, locked};

pub(super) fn unchangeable(source: &str) -> Error {
    Error::Unavailable(format!("the {source} list cannot be changed from here"))
}

impl SettingsCore {
    pub(crate) fn records(
        &self,
        source: &str,
    ) -> Records {
        match source {
            AGENTS => self.agent_records(),
            SESSIONS => Records::Ready(self.hub.read(live_records::sessions)),
            HOSTS => Records::Ready(self.hub.read(live_hosts::hosts)),
            settings::DEVICE_RECORDS => locked(&self.devices).records(|all| device::records(all)),
            other => self.extension_records(other).unwrap_or(Records::Failed),
        }
    }

    pub(crate) fn apply(
        self: &Arc<Self>,
        source: &str,
        record: &str,
        command: RecordCommand,
    ) -> Result<(), Error> {
        if let Some(done) = self.apply_extension((source, record), &command) {
            return done;
        }
        match (source, command) {
            (AGENTS, RecordCommand::Run { action }) if action == REMOVE => {
                self.remove_agent(record)
            },
            (AGENTS, command) if command != RecordCommand::Refresh => {
                self.edit_agents(record, command)
            },
            (SESSIONS, RecordCommand::Run { action }) if action == KILL => self.kill(record),
            (HOSTS, command) if command != RecordCommand::Refresh => {
                self.change_host(record, command)
            },
            (settings::DEVICE_RECORDS, RecordCommand::Run { action })
                if action == REVOKE_DEVICE =>
            {
                self.revoke_device(record);
                Ok(())
            },
            (settings::DEVICE_RECORDS, RecordCommand::Refresh) => {
                self.reread_devices();
                Ok(())
            },
            (_, RecordCommand::Refresh) => {
                self.refresh();
                Ok(())
            },
            (source, _) => Err(unchangeable(source)),
        }
    }

    fn kill(
        &self,
        chat: &str,
    ) -> Result<(), Error> {
        let row = sidebar::RowId::from(chat);
        let title = self
            .hub
            .read(|state| live_records::session_title(state, chat));
        let plan = self
            .hub
            .read(|state| agent::kill(state, &row))
            .map_err(|error| Error::Unavailable(error.to_string()))?
            .failing_as(Some(format!("Couldn't kill the agent on {title}")));
        let (hub, told) = (Arc::clone(&self.hub), Arc::clone(&self.outcome));
        let asked = Asked::record(SESSIONS, chat);
        let outcome: OutcomeSink = Arc::new(move |ended| told(ended.answering(asked.clone())));
        self.handle
            .spawn(async move { runner::run(&hub, plan, &outcome).await });
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::Outcome;
    use crate::model::live::State;
    use crate::test_support::{KILL, KILL_PATH, SettingsRig};

    fn kill() -> RecordCommand {
        RecordCommand::Run {
            action: "kill".into(),
        }
    }

    async fn until_told(rig: &SettingsRig) {
        while rig.told.lock().unwrap().is_empty() {
            tokio::task::yield_now().await;
        }
    }

    async fn first_told(rig: &SettingsRig) -> Option<Outcome> {
        let deadline = std::time::Duration::from_secs(5);
        tokio::time::timeout(deadline, until_told(rig)).await.ok()?;
        rig.told.lock().unwrap().first().cloned()
    }

    async fn a_session_is_killed_on_its_host_and_a_refusal_is_a_toast_under_develop_s_title() {
        let rig = SettingsRig::open(&[KILL]);
        rig.core.apply("sessions", "bo", kill()).unwrap();
        rig.called(KILL_PATH).await;
        let refused = SettingsRig::open(&[]);
        refused
            .daemon
            .answer(("POST", KILL_PATH), 500, r#"{"error":"rig fault"}"#);
        refused.core.apply("sessions", "bo", kill()).unwrap();
        let told = first_told(&refused).await;
        let refusal = Outcome::Refused {
            title: "Couldn't kill the agent on Idea".to_owned(),
            reason: "rig fault".to_owned(),
        };
        let asked = Asked::record(SESSIONS, "bo");
        assert_eq!(told, Some(refusal.answering(asked)));
    }

    async fn a_kill_whose_answer_was_lost_is_not_called_a_failure() {
        let rig = SettingsRig::open(&[]);
        let lost = ("POST", KILL_PATH);
        rig.daemon.proxied(lost, 502, protocol::ANSWER_LOST);
        rig.core.apply("sessions", "bo", kill()).unwrap();
        rig.called(KILL_PATH).await;
        let is_asked = |state: &State| {
            let wanted = ["operations".to_owned()].into();
            let store = &mut state.hosts[0].store.clone();
            store.relist(&wanted).first().cloned()
        };
        let deadline = std::time::Duration::from_secs(5);
        let asked = tokio::time::timeout(deadline, rig.core.hub.until(is_asked)).await;
        assert_eq!(asked.ok().flatten().as_deref(), Some("spaces"));
        assert!(rig.told.lock().unwrap().is_empty());
    }

    #[tokio::test]
    async fn unknown_sessions_are_refused_and_the_live_lists_are_served() {
        let rig = SettingsRig::open(&[]);
        assert!(rig.core.apply("sessions", "ghost", kill()).is_err());
        assert!(
            rig.core
                .apply("hosts", "local", RecordCommand::Refresh)
                .is_ok()
        );
        assert!(matches!(rig.core.records("sessions"), Records::Ready(list) if list.len() == 1));
        assert!(matches!(rig.core.records("hosts"), Records::Ready(list) if list.len() == 1));
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 2] = [
        || {
            Box::pin(
                a_session_is_killed_on_its_host_and_a_refusal_is_a_toast_under_develop_s_title(),
            )
        },
        || Box::pin(a_kill_whose_answer_was_lost_is_not_called_a_failure()),
    ];

    async fn run_all() {
        for case in CASES {
            case().await;
        }
    }

    #[tokio::test]
    async fn a_kill_ends_as_its_computer_says() {
        run_all().await;
    }
}

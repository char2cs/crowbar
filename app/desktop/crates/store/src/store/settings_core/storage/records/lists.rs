use std::sync::Arc;

use daemonapi::Call;

use crate::model::live::{Asked, Outcome};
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
        self: &Arc<Self>,
        chat: &str,
    ) -> Result<(), Error> {
        let client = self
            .hub
            .read(|state| state.client_of_chat(chat))
            .ok_or_else(|| Error::Unavailable("this session is not on a known host".to_owned()))?;
        let title = self
            .hub
            .read(|state| live_records::session_title(state, chat));
        let space = self
            .hub
            .read(|state| live_records::session_space(state, chat))
            .ok_or_else(|| Error::Unavailable("this session's space is not known".to_owned()))?;
        let path = format!("{}/kill", daemonapi::Route::thread(&space, chat));
        let core = Arc::clone(self);
        let chat = chat.to_owned();
        self.handle.spawn(async move {
            let ended = client.send(Call::post(path)).await.map(drop);
            ended.unwrap_or_else(|error| core.kill_refused((&chat, &title), error));
        });
        Ok(())
    }

    fn kill_refused(
        &self,
        (chat, title): (&str, &str),
        error: daemonapi::Error,
    ) {
        tracing::warn!(%error, "a session could not be ended");
        let refused = Outcome::Refused {
            title: format!("Couldn't kill the agent on {title}"),
            reason: crate::Error::Daemon(error).reason(),
        };
        self.answer(Some(Asked::record(SESSIONS, chat)), refused);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::Outcome;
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

    #[tokio::test]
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
}

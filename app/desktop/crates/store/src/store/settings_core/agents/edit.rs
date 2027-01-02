use std::sync::Arc;
use std::sync::atomic::Ordering;

use daemonapi::{Call, Switch};
use settings::{AGENT_ENABLED, AGENT_TOOLS, Change, Error, RecordCommand};

use crate::model::live::Asked;
use crate::model::live::Outcome;
use crate::model::live::Provider;
use crate::model::live::State;
use crate::store::settings_core::agents::records as agent_records;
use crate::store::settings_core::devices::engine_target::EngineTarget;
use crate::store::settings_core::storage::loadable::Loadable;
use crate::store::settings_core::{AGENTS, SettingsCore, locked};

const PROVIDERS_PATH: &str = "/v1/providers";
const SAVE_FAILED: &str = "Could not save providers";
const UNREACHED: &str = "Crowbar could not reach the daemon \u{2014} try again.";

type Edited = (EngineTarget, serde_json::Value, Vec<Provider>);

fn change_agent(
    all: &mut Vec<Provider>,
    at: usize,
    command: RecordCommand,
) -> Result<(), Error> {
    match command {
        RecordCommand::SetFlag { flag, on } if flag == AGENT_ENABLED => {
            enable(all.get_mut(at), Some(on).into())
        },
        RecordCommand::SetFlag { flag, on } if flag == AGENT_TOOLS => {
            enable_tools(all.get_mut(at), Some(on).into())
        },
        RecordCommand::Move { to } => {
            let moved = all.remove(at);
            all.insert(to.min(all.len()), moved);
            Ok(())
        },
        _ => Err(Error::Unavailable("agents have no such action".to_owned())),
    }
}

fn enable(
    provider: Option<&mut Provider>,
    on: Switch,
) -> Result<(), Error> {
    edit_provider(provider, |held| held.enabled = on)
}

fn enable_tools(
    provider: Option<&mut Provider>,
    on: Switch,
) -> Result<(), Error> {
    edit_provider(provider, |held| held.mcp_enabled = on)
}

fn edit_provider(
    provider: Option<&mut Provider>,
    change: impl FnOnce(&mut Provider),
) -> Result<(), Error> {
    provider
        .map(change)
        .ok_or_else(|| Error::Unavailable("that agent is gone".to_owned()))
}

impl SettingsCore {
    pub(crate) fn edit_agents(
        self: &Arc<Self>,
        record: &str,
        command: RecordCommand,
    ) -> Result<(), Error> {
        let (target, body, before) = self
            .hub
            .read(|state| self.change_agents(state, record, command))?;
        let core = Arc::clone(self);
        let asked = Asked::record(AGENTS, record);
        self.handle
            .spawn(async move { core.put_agents((&target, asked), body, before).await });
        Ok(())
    }

    fn change_agents(
        &self,
        state: &State,
        record: &str,
        command: RecordCommand,
    ) -> Result<Edited, Error> {
        let target = EngineTarget::of(state)
            .ok_or_else(|| Error::Unavailable("that host is gone".to_owned()))?;
        let mut agents = locked(&self.agents);
        let Loadable::Ready(all) = &mut *agents else {
            return Err(Error::Unavailable("the agents are not loaded".to_owned()));
        };
        let before = all.clone();
        let at = all
            .iter()
            .position(|provider| provider.id == record)
            .ok_or_else(|| Error::Unavailable(format!("{record} is not an agent of this host")))?;
        change_agent(all, at, command)?;
        Ok((target, agent_records::preferences(all), before))
    }

    async fn put_agents(
        &self,
        (target, asked): (&EngineTarget, Asked),
        body: serde_json::Value,
        before: Vec<Provider>,
    ) {
        let saved = target
            .client
            .fetch::<Vec<Provider>>(Call::put(PROVIDERS_PATH).json(body))
            .await;
        if matches!(&saved, Err(error) if error.answer_lost()) {
            return self.read_agents_anew(target).await;
        }
        if saved.is_ok() {
            self.agents_saved();
        }
        let next = saved.unwrap_or_else(|error| {
            self.save_refused((target, asked), &error);
            before
        });
        let kept = self.keep(target, || *locked(&self.agents) = Loadable::Ready(next));
        if kept.is_some() {
            self.push(Change::Records(AGENTS.to_owned()));
        }
    }
}

impl SettingsCore {
    pub(crate) fn agents_saved(&self) {
        self.agents_revision.fetch_add(1, Ordering::SeqCst);
        (self.signal)();
    }

    pub(crate) fn agents_revision(&self) -> u64 {
        self.agents_revision.load(Ordering::SeqCst)
    }

    fn save_refused(
        &self,
        (target, asked): (&EngineTarget, Asked),
        error: &daemonapi::Error,
    ) {
        tracing::warn!(%error, "the agent preferences were not saved");
        let refused = Outcome::Refused {
            title: SAVE_FAILED.to_owned(),
            reason: UNREACHED.to_owned(),
        };
        self.answer_from(target, asked, refused);
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::store::settings_core::agents::descriptor::descriptors;
    use crate::test_support::{AGENTS, AGENTS_PUT, Route, SettingsRig, agents_ready};
    use settings::Change;

    const TOOLLESS: Route = (
        "GET",
        PROVIDERS_PATH,
        r#"[{"id":"claude","enabled":true,"mcpEnabled":true},{"id":"codex","enabled":true,"mcpEnabled":true,"mcpSupported":false}]"#,
    );

    fn two_agent_updates(all: &[Change]) -> bool {
        all.iter()
            .filter(|change| agents_ready(std::slice::from_ref(change)))
            .count()
            >= 2
    }

    #[tokio::test]
    async fn the_flags_and_order_of_every_agent_are_put_even_of_one_that_takes_no_tools() {
        let upload = ("POST", descriptors::PATH, r#"{"id":"mine","findings":[]}"#);
        let rig = SettingsRig::open(&[TOOLLESS, AGENTS_PUT, upload]);
        rig.agents_ready().await;
        assert_eq!(rig.core.agents_revision(), 0, "reading changes nothing");
        let disable = RecordCommand::SetFlag {
            flag: "enabled".into(),
            on: false,
        };
        rig.core.apply("agents", "codex", disable).unwrap();
        rig.core
            .apply("agents", "codex", RecordCommand::Move { to: 0 })
            .unwrap();
        rig.changes_until(two_agent_updates).await;
        assert_eq!(rig.core.agents_revision(), 2, "one per save");
        rig.core.upload_descriptor(b"id: mine\n".to_vec());
        rig.until(|core| core.agents_revision() == 3).await;
        let puts: Vec<_> = rig
            .daemon
            .seen()
            .into_iter()
            .filter(|call| call.method == "PUT")
            .collect();
        assert_eq!(
            puts[0].body.clone().unwrap()["providers"][1],
            json!({"id": "codex", "disabled": true, "mcpDisabled": false})
        );
        let moved = puts[1].body.clone().unwrap();
        assert_eq!(moved["providers"][0]["id"], "codex", "the new order");
    }

    async fn until_told(rig: &SettingsRig) {
        while rig.told.lock().unwrap().is_empty() {
            tokio::task::yield_now().await;
        }
    }

    #[tokio::test]
    async fn an_unknown_flag_and_an_unknown_agent_cannot_be_changed_and_a_refused_save_is_a_toast()
    {
        let rig = SettingsRig::open(&[AGENTS]);
        rig.agents_ready().await;
        let installed = RecordCommand::SetFlag {
            flag: "connected".into(),
            on: true,
        };
        assert!(rig.core.apply("agents", "codex", installed).is_err());
        assert!(
            rig.core
                .apply("agents", "ghost", RecordCommand::Move { to: 0 })
                .is_err()
        );
        let disable = RecordCommand::SetFlag {
            flag: "enabled".into(),
            on: false,
        };
        rig.core.apply("agents", "codex", disable).unwrap();
        let deadline = std::time::Duration::from_secs(5);
        let told = tokio::time::timeout(deadline, until_told(&rig)).await;
        assert!(told.is_ok(), "no toast for the refused save");
        let refused = Outcome::Refused {
            title: "Could not save providers".into(),
            reason: "Crowbar could not reach the daemon \u{2014} try again.".into(),
        };
        let asked = Asked::record(super::AGENTS, "codex");
        assert_eq!(*rig.told.lock().unwrap(), [refused.answering(asked)]);
        assert_eq!(rig.core.agents_revision(), 0, "nothing was saved");
    }
}

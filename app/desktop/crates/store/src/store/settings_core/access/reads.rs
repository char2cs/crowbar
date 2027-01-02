use std::sync::Arc;

use daemonapi::Call;
use settings::{Change, DEVICE_RECORDS, Key, Value};

use crate::error::Result;
use crate::model::live::Outcome;
use crate::store::settings_core::agents::{PERMISSION, PERMISSION_PATH};
use crate::store::settings_core::devices::engine_target::EngineTarget;
use crate::store::settings_core::storage::loadable::Loadable;
use crate::store::settings_core::{AGENTS, DESCRIPTORS, SettingsCore, locked};
use crate::{
    model::live::fleet::catalog as providers, store::settings_core::agents::descriptor::descriptors,
};

const LISTS: usize = 3;

impl SettingsCore {
    pub(crate) async fn when_the_daemon_answers(
        &self,
        target: &EngineTarget,
    ) {
        self.hub.until(|state| target.has_answered(state)).await;
        if self.hub.read(|state| target.is_live(state)) {
            return;
        }
        let failed = self.keep(target, || {
            *locked(&self.agents) = Loadable::Failed;
            *locked(&self.descriptors) = Loadable::Failed;
            *locked(&self.devices) = Loadable::Failed;
        });
        if failed.is_some() {
            self.push_records([AGENTS, DESCRIPTORS, DEVICE_RECORDS]);
        }
        self.hub.until(|state| target.has_gone_live(state)).await;
    }

    fn push_records(
        &self,
        sources: [&str; LISTS],
    ) {
        for source in sources {
            self.push(Change::Records(source.to_owned()));
        }
    }

    pub(crate) async fn read_descriptors(
        &self,
        target: &EngineTarget,
    ) {
        let listed = descriptors::list(&target.client).await;
        let next = Loadable::listed(listed, "descriptors");
        let kept = self.keep(target, || *locked(&self.descriptors) = next);
        if kept.is_some() {
            self.push(Change::Records(DESCRIPTORS.to_owned()));
        }
    }

    pub(crate) fn upload_descriptor(
        self: &Arc<Self>,
        text: Vec<u8>,
    ) {
        let Some(target) = self.engine_target() else {
            return;
        };
        let core = Arc::clone(self);
        self.handle.spawn(async move {
            core.install_descriptor(&target, text).await;
        });
    }

    async fn install_descriptor(
        &self,
        target: &EngineTarget,
        text: Vec<u8>,
    ) {
        match descriptors::upload(&target.client, text).await {
            Ok(_) => self.agents_saved(),
            Err(error) if error.answer_lost() => return self.read_agents_anew(target).await,
            Err(error) => (self.outcome)(Outcome::Failed(error.reason())),
        }
        self.read_agents(target).await;
        self.read_descriptors(target).await;
    }

    pub(crate) async fn read_permission(
        &self,
        target: &EngineTarget,
    ) {
        if let Err(error) = self.ask_permission(target).await {
            tracing::warn!(%error, "the default permission level could not be read");
        }
    }

    pub(crate) async fn ask_permission(
        &self,
        target: &EngineTarget,
    ) -> Result<()> {
        let data = target.client.send(Call::get(PERMISSION_PATH)).await?;
        let level = data.get("level").and_then(serde_json::Value::as_str);
        let Some(level) = level.map(str::to_owned) else {
            return Ok(());
        };
        let value = Value::Text(level);
        let kept = self.keep(target, || {
            locked(&self.values).insert(PERMISSION.to_owned(), value.clone());
        });
        if kept.is_some() {
            self.push(Change::Setting(Key::new(PERMISSION), value));
        }
        Ok(())
    }

    pub(crate) async fn read_agents(
        &self,
        target: &EngineTarget,
    ) {
        let listed = providers::list(&target.client).await;
        let next = Loadable::listed(listed, "agents");
        let kept = self.keep(target, || *locked(&self.agents) = next);
        if kept.is_some() {
            self.push(Change::Records(AGENTS.to_owned()));
        }
    }
}

#[cfg(test)]
mod tests {
    use settings::{RecordCommand, Records};

    use super::*;
    use crate::model::live::LinkState;
    use crate::test_support::{AGENTS, LEVEL_TRUSTED, SettingsRig};

    #[tokio::test]
    async fn the_agents_and_the_permission_level_come_from_the_daemon() {
        let rig = SettingsRig::open(&[LEVEL_TRUSTED, AGENTS]);
        assert_eq!(rig.core.records("agents"), Records::Loading);
        rig.agents_ready().await;
        assert!(matches!(rig.core.records("agents"), Records::Ready(list) if list.len() == 2));
        assert_eq!(
            rig.core.get(&Key::new("defaultPermissionLevel")),
            Some(Value::Text("trusted".into()))
        );
    }

    #[tokio::test]
    async fn the_lists_wait_for_the_link_and_fail_while_it_is_down_or_the_daemon_is_silent() {
        let waiting = SettingsRig::open_on(LinkState::Connecting, &[AGENTS]);
        tokio::task::yield_now().await;
        assert_eq!(waiting.core.records("agents"), Records::Loading);
        waiting
            .core
            .hub
            .edit(|state| state.link("local", LinkState::Live));
        waiting.agents_ready().await;
        assert!(matches!(waiting.core.records("agents"), Records::Ready(list) if list.len() == 2));
        let down = SettingsRig::open_on(LinkState::Down, &[AGENTS]);
        down.agents_ready().await;
        assert_eq!(down.core.records("agents"), Records::Failed);
        assert_eq!(down.core.records("devices"), Records::Failed);
        down.core
            .hub
            .edit(|state| state.link("local", LinkState::Live));
        down.agents_ready().await;
        assert!(matches!(down.core.records("agents"), Records::Ready(list) if list.len() == 2));
        let silent = SettingsRig::open(&[]);
        silent.agents_ready().await;
        assert_eq!(silent.core.records("agents"), Records::Failed);
        silent.daemon.ok(AGENTS.0, AGENTS.1, AGENTS.2);
        let retried = silent.core.apply("agents", "", RecordCommand::Refresh);
        assert!(retried.is_ok(), "{retried:?}");
        silent.agents_ready().await;
        assert!(matches!(silent.core.records("agents"), Records::Ready(list) if list.len() == 2));
    }
}

use std::sync::Arc;

use daemonapi::Call;
use settings::{Change, DEVICE_RECORDS, Key, Value};

use crate::live::Outcome;
use crate::store::settings_core::agents::{PERMISSION, PERMISSION_PATH};
use crate::store::settings_core::engine_target::EngineTarget;
use crate::store::settings_core::loadable::Loadable;
use crate::store::settings_core::{AGENTS, DESCRIPTORS, SettingsCore, locked};
use crate::{live::fleet::catalog as providers, store::settings_core::agents::descriptors};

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
        let next = match descriptors::list(&target.client).await {
            Ok(all) => Loadable::Ready(all),
            Err(error) => {
                tracing::warn!(%error, "the descriptors could not be listed");
                Loadable::Failed
            },
        };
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
        if let Err(error) = descriptors::upload(&target.client, text).await {
            (self.outcome)(Outcome::Failed(error.reason()));
        }
        self.read_agents(target).await;
        self.read_descriptors(target).await;
    }

    pub(crate) async fn read_permission(
        &self,
        target: &EngineTarget,
    ) {
        let answer = target.client.send(Call::get(PERMISSION_PATH)).await;
        let level = answer
            .inspect_err(|error| {
                tracing::warn!(%error, "the default permission level could not be read");
            })
            .ok()
            .and_then(|data| data.get("level")?.as_str().map(str::to_owned));
        let Some(level) = level else {
            return;
        };
        let value = Value::Text(level);
        let kept = self.keep(target, || {
            locked(&self.values).insert(PERMISSION.to_owned(), value.clone());
        });
        if kept.is_some() {
            self.push(Change::Setting(Key::new(PERMISSION), value));
        }
    }

    pub(crate) async fn read_agents(
        &self,
        target: &EngineTarget,
    ) {
        let next = match providers::list(&target.client).await {
            Ok(all) => Loadable::Ready(all),
            Err(error) => {
                tracing::warn!(%error, "the agents could not be listed");
                Loadable::Failed
            },
        };
        let kept = self.keep(target, || *locked(&self.agents) = next);
        if kept.is_some() {
            self.push(Change::Records(AGENTS.to_owned()));
        }
    }
}

#[cfg(test)]
mod tests {
    use settings::Records;

    use super::*;
    use crate::live::LinkState;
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
    }
}

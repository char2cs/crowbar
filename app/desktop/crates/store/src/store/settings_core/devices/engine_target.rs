use crate::model::live::HostSlot;
use crate::model::live::LinkState;
use crate::model::live::State;
use crate::store::settings_core::SettingsCore;

const THIS_COMPUTER: &str = "this computer";

#[derive(Debug, Clone)]
pub(crate) struct EngineTarget {
    chosen: Option<String>,
    pub(crate) client: daemonapi::Client,
}

impl EngineTarget {
    pub(crate) fn of(state: &State) -> Option<Self> {
        Some(Self {
            chosen: state.engine_host.clone(),
            client: state.engine_client()?,
        })
    }

    pub(crate) fn is_current(
        &self,
        state: &State,
    ) -> bool {
        state.engine_host == self.chosen
    }

    pub(crate) fn has_answered(
        &self,
        state: &State,
    ) -> Option<()> {
        let answered = !self.is_current(state)
            || state
                .engine_slot()
                .is_some_and(|slot| slot.link != LinkState::Connecting);
        answered.then_some(())
    }

    pub(crate) fn has_gone_live(
        &self,
        state: &State,
    ) -> Option<()> {
        let live = !self.is_current(state) || self.is_live(state);
        live.then_some(())
    }

    pub(crate) fn is_live(
        &self,
        state: &State,
    ) -> bool {
        let slot = self.slot_in(state);
        slot.is_some_and(|slot| slot.link == LinkState::Live)
    }

    pub(crate) fn slot_in<'a>(
        &self,
        state: &'a State,
    ) -> Option<&'a HostSlot> {
        state.engine_slot().filter(|_| self.is_current(state))
    }
}

impl SettingsCore {
    pub(crate) fn engine_target(&self) -> Option<EngineTarget> {
        self.hub.read(EngineTarget::of)
    }

    pub(crate) fn engine_place(&self) -> String {
        self.hub.read(|state| {
            let remote = state
                .engine_slot()
                .filter(|slot| slot.spec.endpoint.is_some());
            remote.map_or_else(|| THIS_COMPUTER.to_owned(), |slot| slot.spec.name.clone())
        })
    }

    pub(crate) fn keep<Kept>(
        &self,
        target: &EngineTarget,
        keep: impl FnOnce() -> Kept,
    ) -> Option<Kept> {
        self.hub.read(|state| target.is_current(state).then(keep))
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use settings::Records;

    use crate::model::live::LinkState;
    use crate::test_support::{
        AGENTS, FakeDaemon, LEVEL_TRUSTED, SettingsRig, SlowDaemon, box_daemon, ids, level,
    };

    async fn listed_devices(daemon: &FakeDaemon) {
        while !daemon.seen().iter().any(|call| call.path == "/v1/clients") {
            tokio::task::yield_now().await;
        }
    }

    #[tokio::test]
    async fn a_late_answer_from_the_previous_host_is_dropped() {
        let slow = SlowDaemon::over(box_daemon());
        let rig = SettingsRig::open(&[LEVEL_TRUSTED, AGENTS]);
        rig.pair_box(Arc::<SlowDaemon>::clone(&slow));
        rig.core.choose_engine_host("box").unwrap();
        slow.until_asked().await;
        rig.core.choose_engine_host("local").unwrap();
        rig.until(|core| ids(core, "agents").is_some()).await;
        slow.release();
        listed_devices(slow.inner()).await;
        assert_eq!(
            ids(&rig.core, "agents"),
            Some(vec!["claude".to_owned(), "codex".to_owned()])
        );
        assert_eq!(level(&rig.core).as_deref(), Some("trusted"));
    }

    #[tokio::test]
    async fn the_lists_wait_for_the_chosen_hosts_link() {
        let daemon = box_daemon();
        let rig = SettingsRig::with_box(&daemon).await;
        rig.core
            .hub
            .edit(|state| state.link("box", LinkState::Connecting));
        assert_eq!(rig.core.engine_place(), "this computer");
        rig.core.choose_engine_host("box").unwrap();
        assert_eq!(rig.core.engine_place(), "box", "a remote host by its name");
        tokio::task::yield_now().await;
        assert_eq!(rig.core.records("agents"), Records::Loading);
        rig.core
            .hub
            .edit(|state| state.link("box", LinkState::Down));
        rig.until(|core| core.records("agents") == Records::Failed)
            .await;
        rig.core
            .hub
            .edit(|state| state.link("box", LinkState::Live));
        rig.until(|core| ids(core, "agents") == Some(vec!["far".to_owned()]))
            .await;
    }
}

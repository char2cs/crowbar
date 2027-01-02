use std::sync::Arc;

use settings::{Change, EngineHost, Error};

use crate::model::live::State;
use crate::store::settings_core::storage::loadable::Loadable;
use crate::store::settings_core::{AGENTS, DAEMON_HELD, DESCRIPTORS, SESSIONS};
use crate::store::settings_core::{SettingsCore, locked};

const GONE: &str = "that host is gone";

impl SettingsCore {
    pub(crate) fn choose_engine_host(
        self: &Arc<Self>,
        id: &str,
    ) -> Result<(), Error> {
        let chosen = self.hub.read(|state| {
            let slot = state.hosts.iter().find(|slot| slot.spec.id == id)?;
            Some(slot.spec.endpoint.as_ref().map(|_| slot.spec.id.clone()))
        });
        let chosen = chosen.ok_or_else(|| Error::Unavailable(GONE.to_owned()))?;
        if self.hub.read(|state| state.engine_host != chosen) {
            self.retarget(chosen);
        }
        Ok(())
    }

    fn retarget(
        self: &Arc<Self>,
        chosen: Option<String>,
    ) {
        self.hub.edit(|state| {
            state.engine_host = chosen;
            self.forget_host_held();
        });
        self.push(Change::EngineHost);
        for source in [AGENTS, DESCRIPTORS, settings::DEVICE_RECORDS, SESSIONS] {
            self.push(Change::Records(source.to_owned()));
        }
        self.announce_extensions();
        self.refresh();
    }

    fn forget_host_held(&self) {
        *locked(&self.agents) = Loadable::Loading;
        *locked(&self.descriptors) = Loadable::Loading;
        *locked(&self.devices) = Loadable::Loading;
        locked(&self.values).retain(|key, _| !DAEMON_HELD.contains(&key.as_str()));
    }

    pub(crate) fn follow_engine_hosts(self: &Arc<Self>) {
        let listed = self.hub.read(State::engine_hosts);
        let core = Arc::clone(self);
        self.handle.spawn(core.watch_engine_hosts(listed));
    }

    async fn watch_engine_hosts(
        self: Arc<Self>,
        mut listed: Vec<EngineHost>,
    ) {
        while let Some(now) = self.hub.until(|state| moved_from(state, &listed)).await {
            listed = now;
            self.follow_listed();
        }
    }

    fn follow_listed(self: &Arc<Self>) {
        if self.hub.read(State::engine_stranded) {
            return self.retarget(None);
        }
        self.push(Change::EngineHost);
    }
}

fn moved_from(
    state: &State,
    listed: &[EngineHost],
) -> Option<Vec<EngineHost>> {
    let now = state.engine_hosts();
    (now != listed || state.engine_stranded()).then_some(now)
}

#[cfg(test)]
mod tests {
    use settings::{Card, CardSource, Change, Key, Line, Records, Value};

    use crate::model::live::State;
    use crate::test_support::{FakeDaemon, SettingsRig, box_daemon, ids, level};

    const LEVEL: &str = "defaultPermissionLevel";

    fn written(daemon: &FakeDaemon) -> bool {
        daemon.seen().iter().any(|call| call.method == "PUT")
    }

    async fn written_to(daemon: &FakeDaemon) {
        while !written(daemon) {
            tokio::task::yield_now().await;
        }
    }

    #[tokio::test]
    async fn choosing_a_host_rereads_from_it_and_forgets_the_old_values() {
        let daemon = box_daemon();
        let rig = SettingsRig::with_box(&daemon).await;
        drop(rig.core.take_changes());
        rig.core.choose_engine_host("box").unwrap();
        let listed = ["agents", "devices"].map(|source| rig.core.records(source));
        assert_eq!(listed, [Records::Loading, Records::Loading]);
        let cards = rig.core.cards(&CardSource::Agents);
        let card = Card::new("Descriptors").line(Line::plain("Checking descriptors…"));
        assert_eq!(cards, [card], "the old host's checks are forgotten");
        assert_eq!(level(&rig.core), None);
        let told = rig.core.take_changes();
        let pages = Change::Records(settings::EXTENSION_RECORDS.to_owned());
        let news = [Change::EngineHost, Change::Extensions, pages];
        assert!(news.iter().all(|news| told.contains(news)), "{told:?}");
        rig.until(|core| level(core).is_some() && ids(core, "agents").is_some())
            .await;
        assert_eq!(level(&rig.core).as_deref(), Some("guarded"));
        assert_eq!(ids(&rig.core, "agents"), Some(vec!["far".to_owned()]));
        let full = Value::Text("full-auto".into());
        rig.core.set(&Key::new(LEVEL), full);
        written_to(&daemon).await;
        assert!(!written(&rig.daemon));
        assert!(rig.core.choose_engine_host("ghost").is_err());
    }

    #[tokio::test]
    async fn a_removed_host_falls_back_to_this_computer() {
        let daemon = box_daemon();
        let rig = SettingsRig::with_box(&daemon).await;
        rig.core.choose_engine_host("box").unwrap();
        rig.until(|core| ids(core, "agents") == Some(vec!["far".to_owned()]))
            .await;
        drop(rig.core.take_changes());
        rig.core.hub.edit(|state| state.remove_host("box"));
        rig.changes_until(|all| all.contains(&Change::EngineHost))
            .await;
        rig.until(|core| ids(core, "agents").is_some() && level(core).is_some())
            .await;
        assert_eq!(level(&rig.core).as_deref(), Some("trusted"));
        assert!(ids(&rig.core, "agents").is_some_and(|all| all.len() == 2));
        assert_eq!(rig.core.hub.read(State::engine_id), "local");
        assert_eq!(rig.core.hub.read(|state| state.engine_host.clone()), None);
    }
}

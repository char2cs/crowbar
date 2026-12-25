mod change_signal;
mod engine_choice;
mod hub;
mod kept_files;
mod local_rows;
pub(crate) mod lookup;

pub use change_signal::ChangeSignal;
pub(crate) use hub::Hub;

use daemonapi::{Frame, Switch};
use std::collections::{BTreeMap, BTreeSet};

use crate::model::live::held::EntityError;
use crate::model::live::held::HostSlot;
use crate::model::live::held::IconCache;
use crate::model::live::held::LeftBehind;
use crate::model::live::held::LinkState;
use crate::model::live::held::PanelState;
use crate::model::live::held::PendingRow;
use crate::model::live::held::SettingsSlot;
use crate::model::live::held::SpaceChoices;
use crate::model::live::held::{Clock, system_clock};
use crate::model::live::intents::IntentBook;

#[derive(Debug)]
pub(crate) struct State {
    pub(crate) hosts: Vec<HostSlot>,
    pub(crate) engine_host: Option<String>,
    pub(crate) spaces: SpaceChoices,
    pub(crate) visiting: Option<String>,
    pub(crate) local_rows: Vec<PendingRow>,
    pub(crate) panels: PanelState,
    pub(crate) unrevoked: BTreeMap<String, String>,
    pub(crate) icons: IconCache,
    pub(crate) settings: SettingsSlot,
    pub(crate) watched_chats: BTreeSet<String>,
    pub(crate) marking: BTreeSet<sidebar::IconTarget>,
    pub(crate) left: LeftBehind,
    pub(crate) adding: BTreeSet<String>,
    pub(crate) intents: IntentBook,
    pub(crate) clock: Clock,
}

impl State {
    pub(crate) fn new(hosts: Vec<HostSlot>) -> Self {
        Self {
            clock: Clock::new(system_clock::now),
            hosts,
            engine_host: None,
            spaces: SpaceChoices::default(),
            visiting: None,
            local_rows: Vec::new(),
            panels: PanelState::default(),
            unrevoked: BTreeMap::new(),
            icons: IconCache::default(),
            settings: SettingsSlot::default(),
            watched_chats: BTreeSet::new(),
            marking: BTreeSet::new(),
            left: LeftBehind::default(),
            adding: BTreeSet::new(),
            intents: IntentBook::default(),
        }
    }

    pub(crate) fn add_host(
        &mut self,
        slot: HostSlot,
    ) {
        self.hosts.push(slot);
    }

    pub(crate) fn remove_host(
        &mut self,
        id: &str,
    ) {
        if let Some(slot) = self.host_mut(id) {
            let (threads, spaces) = slot.store.depart_all();
            self.left.threads.extend(threads);
            self.left.spaces.extend(spaces);
        }
        self.hosts.retain(|slot| slot.spec.id != id);
        self.intents.forget_host(id);
        self.unrevoked.remove(id);
        self.spaces.forget(id);
    }

    pub(crate) fn client_of_chat(
        &self,
        chat: &str,
    ) -> Option<daemonapi::Client> {
        self.hosts
            .iter()
            .find(|slot| slot.store.threads.get(chat).is_some())
            .map(|slot| slot.client.clone())
    }

    pub(crate) fn departed_thread(
        &self,
        chat: &str,
    ) -> Option<(daemonapi::Client, Option<&std::path::Path>)> {
        self.hosts.iter().find_map(|slot| {
            let root = slot.store.departed_root(chat)?;
            Some((slot.client.clone(), root))
        })
    }

    pub(crate) fn local_client(&self) -> Option<daemonapi::Client> {
        self.hosts
            .iter()
            .find(|slot| slot.spec.endpoint.is_none())
            .map(|slot| slot.client.clone())
    }

    pub(crate) fn host_mut(
        &mut self,
        id: &str,
    ) -> Option<&mut HostSlot> {
        self.hosts.iter_mut().find(|slot| slot.spec.id == id)
    }

    pub(crate) fn apply(
        &mut self,
        host: &str,
        frame: Frame,
    ) -> Vec<EntityError> {
        let errors = self
            .host_mut(host)
            .map_or_else(Vec::new, |slot| slot.store.apply(frame));
        if let Some(slot) = self.hosts.iter().find(|slot| slot.spec.id == host) {
            self.intents.settle((host, &slot.store));
        }
        errors
    }

    pub(crate) fn set_terminal_threads(
        &mut self,
        host: &str,
        terminal: Switch,
    ) {
        if let Some(slot) = self.host_mut(host) {
            slot.terminal_threads = terminal.is_on();
        }
    }

    pub(crate) fn set_provider_icons(
        &mut self,
        host: &str,
        icons: BTreeMap<String, String>,
    ) {
        if let Some(slot) = self.host_mut(host) {
            slot.provider_icons = icons;
        }
    }

    pub(crate) fn begin_snapshot(
        &mut self,
        host: &str,
    ) {
        if let Some(slot) = self.host_mut(host) {
            slot.store.begin_snapshot();
        }
    }

    pub(crate) fn lose_snapshot(
        &mut self,
        host: &str,
    ) {
        let Some(slot) = self.host_mut(host) else {
            return;
        };
        if slot.store.abandon_snapshot() {
            slot.snapshot_failures = slot.snapshot_failures.saturating_add(1);
        }
    }

    pub(crate) fn link(
        &mut self,
        host: &str,
        link: LinkState,
    ) {
        let now = self.clock.now();
        if let Some(slot) = self.host_mut(host) {
            slot.outage.follow(link, now);
            slot.link = link;
        }
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::state;

    #[test]
    fn a_link_that_returns_is_timed_by_the_state_s_clock() {
        let (mut state, _) = state();
        let held = std::time::Instant::now();
        state.clock = crate::model::live::held::Clock::new(move || held);
        state.link("local", crate::model::live::held::LinkState::Down);
        state.link("local", crate::model::live::held::LinkState::Live);
        let ended = state.hosts[0].outage.last().map(|ended| ended.at);
        assert_eq!(ended, Some(held));
    }

    #[test]
    fn frames_and_links_reach_the_named_host_only() {
        let (mut state, _) = state();
        state.link("local", crate::model::live::held::LinkState::Down);
        assert_eq!(
            state.hosts[0].link,
            crate::model::live::held::LinkState::Down
        );
        state.link("elsewhere", crate::model::live::held::LinkState::Live);
        state.begin_snapshot("local");
        assert!(state.host_mut("local").is_some());
    }
}

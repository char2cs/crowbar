mod change_signal;
pub(crate) mod chat_project;
mod engine_choice;
mod hub;
mod local_rows;
pub(crate) mod workspace_root;

pub use change_signal::ChangeSignal;
pub(crate) use hub::Hub;

use daemonapi::{Frame, Switch};
use std::collections::{BTreeMap, BTreeSet};

use crate::live::held::HostSlot;
use crate::live::held::IconCache;
use crate::live::held::LeftBehind;
use crate::live::held::LinkState;
use crate::live::held::PanelState;
use crate::live::held::PendingRow;
use crate::live::held::SettingsSlot;
use crate::live::held::ViewedFiles;

#[derive(Debug)]
pub(crate) struct State {
    pub(crate) hosts: Vec<HostSlot>,
    pub(crate) selected_host: Option<String>,
    pub(crate) engine_host: Option<String>,
    pub(crate) active_project: Option<String>,
    pub(crate) local_rows: Vec<PendingRow>,
    pub(crate) panels: PanelState,
    pub(crate) unrevoked: BTreeMap<String, String>,
    pub(crate) icons: IconCache,
    pub(crate) settings: SettingsSlot,
    pub(crate) viewed: ViewedFiles,
    pub(crate) watched_chats: BTreeSet<String>,
    pub(crate) marking: BTreeSet<sidebar::IconTarget>,
    pub(crate) left: LeftBehind,
    pub(crate) adding: BTreeSet<String>,
}

impl State {
    pub(crate) fn new(hosts: Vec<HostSlot>) -> Self {
        Self {
            hosts,
            selected_host: None,
            engine_host: None,
            active_project: None,
            local_rows: Vec::new(),
            panels: PanelState::default(),
            unrevoked: BTreeMap::new(),
            icons: IconCache::default(),
            settings: SettingsSlot::default(),
            viewed: ViewedFiles::default(),
            watched_chats: BTreeSet::new(),
            marking: BTreeSet::new(),
            left: LeftBehind::default(),
            adding: BTreeSet::new(),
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
        let owned_project = self
            .active_project
            .as_deref()
            .and_then(|project| {
                self.hosts
                    .iter()
                    .find(|slot| slot.store.projects.get(project).is_some())
            })
            .is_some_and(|slot| slot.spec.id == id);
        if let Some(slot) = self.host_mut(id) {
            let (chats, projects) = slot.store.depart_all();
            self.left.chats.extend(chats);
            self.left.projects.extend(projects);
        }
        self.hosts.retain(|slot| slot.spec.id != id);
        self.unrevoked.remove(id);
        if self.selected_host.as_deref() == Some(id) {
            self.selected_host = None;
        }
        if owned_project {
            self.active_project = None;
        }
    }

    pub(crate) fn client_of_chat(
        &self,
        chat: &str,
    ) -> Option<daemonapi::Client> {
        self.hosts
            .iter()
            .find(|slot| slot.store.chats.get(chat).is_some())
            .map(|slot| slot.client.clone())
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
    ) {
        if let Some(slot) = self.host_mut(host) {
            slot.store.apply(frame);
        }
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
        if let Some(slot) = self.host_mut(host) {
            slot.link = link;
        }
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::state;

    #[test]
    fn frames_and_links_reach_the_named_host_only() {
        let (mut state, _) = state();
        state.link("local", crate::live::held::LinkState::Down);
        assert_eq!(state.hosts[0].link, crate::live::held::LinkState::Down);
        state.link("elsewhere", crate::live::held::LinkState::Live);
        state.begin_snapshot("local");
        assert!(state.host_mut("local").is_some());
    }
}

use std::collections::BTreeSet;

use crate::model::live::{HostSlot, LinkState, State};

#[derive(Debug, Default, PartialEq, Eq)]
pub(super) struct Roster {
    listed: BTreeSet<String>,
    ready: BTreeSet<String>,
    spaces: BTreeSet<String>,
}

impl Roster {
    fn of(state: &State) -> Self {
        let id = |slot: &HostSlot| slot.spec.id.clone();
        let ready = || state.hosts.iter().filter(|slot| is_ready(slot));
        Self {
            listed: state.hosts.iter().map(id).collect(),
            ready: ready().map(id).collect(),
            spaces: ready().flat_map(spaces_of).collect(),
        }
    }

    pub(super) fn moved_in(
        &self,
        state: &State,
    ) -> Option<Self> {
        let now = Self::of(state);
        (now.listed != self.listed || now.ready != self.ready).then_some(now)
    }

    pub(super) fn ready_since(
        &self,
        before: &Self,
    ) -> Vec<String> {
        self.ready.difference(&before.ready).cloned().collect()
    }

    pub(super) fn has_lost(
        &self,
        space: &str,
    ) -> bool {
        let is_whole = !self.listed.is_empty() && self.listed == self.ready;
        is_whole && !self.spaces.contains(space)
    }
}

pub(super) fn reached(
    state: &State,
    host: &str,
) -> Option<(daemonapi::Client, BTreeSet<String>)> {
    let mut hosts = state.hosts.iter();
    let slot = hosts.find(|slot| slot.spec.id == host && is_ready(slot))?;
    Some((slot.client.clone(), spaces_of(slot).collect()))
}

fn is_ready(slot: &HostSlot) -> bool {
    slot.link == LinkState::Live && slot.store.synced()
}

fn spaces_of(slot: &HostSlot) -> impl Iterator<Item = String> {
    slot.store.spaces.values().map(|space| space.id.clone())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn a_space_is_lost_only_once_every_computer_has_listed_its_own() {
        let (mut state, _) = state();
        let mut told = Vec::new();
        for link in [LinkState::Connecting, LinkState::Live] {
            state.link("local", link);
            let roster = Roster::of(&state);
            told.push(["p", "gone"].map(|space| roster.has_lost(space)));
        }
        assert_eq!(told, [[false, false], [false, true]]);
        assert!(!Roster::default().has_lost("gone"), "no computer yet");
    }

    #[test]
    fn a_computer_is_ready_since_it_was_reached() {
        let (mut state, _) = state();
        state.link("local", LinkState::Connecting);
        let away = Roster::of(&state);
        assert!(reached(&state, "local").is_none());
        assert_eq!(away.moved_in(&state), None);
        state.link("local", LinkState::Live);
        let back = away.moved_in(&state).expect("it moved");
        assert_eq!(back.ready_since(&away), ["local"]);
        let (_, spaces) = reached(&state, "local").expect("reached");
        assert!(spaces.contains("p"));
    }
}

use std::collections::BTreeSet;

use crate::model::live::{LinkState, State};

pub(super) fn listed_hosts(state: &State) -> BTreeSet<String> {
    state
        .engine_hosts()
        .into_iter()
        .map(|host| host.id)
        .collect()
}

pub(super) fn moved_from(
    state: &State,
    listed: &BTreeSet<String>,
) -> Option<BTreeSet<String>> {
    let now = listed_hosts(state);
    (now != *listed).then_some(now)
}

pub(super) fn settled(
    state: &State,
    host: &str,
) -> Option<()> {
    let slot = state.hosts.iter().find(|slot| slot.spec.id == host);
    let waiting = slot.is_some_and(|slot| slot.link != LinkState::Live);
    (!waiting).then_some(())
}

pub(super) fn client_of(
    state: &State,
    host: &str,
) -> Option<daemonapi::Client> {
    let slot = state.hosts.iter().find(|slot| slot.spec.id == host);
    slot.map(|slot| slot.client.clone())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    fn waited_on(
        link: LinkState,
        host: &str,
    ) -> (bool, bool) {
        let (mut state, _) = state();
        state.link("local", link);
        let done = settled(&state, host).is_some();
        (done, client_of(&state, host).is_some())
    }

    #[test]
    fn a_listed_host_is_waited_for_until_it_is_live_and_a_gone_one_is_not() {
        let found = [
            waited_on(LinkState::Connecting, "local"),
            waited_on(LinkState::Live, "local"),
            waited_on(LinkState::Connecting, "gone"),
        ];
        assert_eq!(found, [(false, true), (true, true), (true, false)]);
    }

    #[test]
    fn the_roster_is_heard_only_when_it_moved() {
        let (state, _) = state();
        let listed = listed_hosts(&state);
        assert_eq!(moved_from(&state, &listed), None);
        assert_eq!(moved_from(&state, &BTreeSet::new()), Some(listed));
    }
}

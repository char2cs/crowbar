use sidebar::{Host, HostId, HostState};

use crate::model::live::{HostSlot, LinkState, State};
use crate::model::sidebar::reads::host_of_slot;
use crate::model::sidebar::sidebar_view::space_switcher::unpaired_hosts::UnpairedHosts;

pub(crate) fn hosts(
    state: &State,
    unpaired: UnpairedHosts,
) -> Vec<Host> {
    let slots = state.hosts.iter();
    slots.map(|slot| named(slot, unpaired)).collect()
}

fn named(
    slot: &HostSlot,
    unpaired: UnpairedHosts,
) -> Host {
    let host = host_of_slot(slot);
    match (slot.link, unpaired) {
        (LinkState::Unpaired, UnpairedHosts::Named) => Host {
            state: HostState::NeedsRepair,
            ..host
        },
        _ => host,
    }
}

pub(crate) fn shown_host(state: &State) -> Option<HostId> {
    crate::model::sidebar::reads::shown(state).map(|slot| HostId::from(slot.spec.id.as_str()))
}

#[cfg(test)]
mod tests {
    use sidebar::HostKind;

    use super::*;
    use crate::test_support::state;

    #[test]
    fn each_followed_host_is_listed_with_its_kind_and_link() {
        let (mut state, _) = state();
        state.hosts[0].spec.endpoint = None;
        let local = hosts(&state, UnpairedHosts::Offline);
        assert_eq!(
            (local[0].name.as_str(), local[0].state, local[0].kind),
            ("This computer", HostState::Probing, HostKind::Local)
        );
        state.hosts[0].spec.endpoint = Some("box:3737".into());
        assert_eq!(
            hosts(&state, UnpairedHosts::Offline)[0].kind,
            HostKind::Remote
        );
    }

    #[test]
    fn a_host_that_took_the_key_away_is_named_only_to_who_asks() {
        let (mut state, _) = state();
        let cases = [
            (LinkState::Unpaired, HostState::NeedsRepair),
            (LinkState::Down, HostState::Down),
        ];
        for (link, named) in cases {
            state.hosts[0].link = link;
            let told = |unpaired| hosts(&state, unpaired)[0].state;
            assert_eq!(told(UnpairedHosts::Offline), HostState::Down);
            assert_eq!(told(UnpairedHosts::Named), named);
        }
    }
}

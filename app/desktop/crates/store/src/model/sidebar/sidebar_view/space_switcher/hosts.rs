use sidebar::{Host, HostId};

use crate::model::live::State;
use crate::model::sidebar::reads::host_of_slot;

pub(crate) fn hosts(state: &State) -> Vec<Host> {
    state.hosts.iter().map(host_of_slot).collect()
}

pub(crate) fn shown_host(state: &State) -> Option<HostId> {
    crate::model::sidebar::reads::shown(state).map(|slot| HostId::from(slot.spec.id.as_str()))
}

#[cfg(test)]
mod tests {
    use sidebar::{HostKind, HostState};

    use super::*;
    use crate::test_support::state;

    #[test]
    fn each_followed_host_is_listed_with_its_kind_and_link() {
        let (mut state, _) = state();
        state.hosts[0].spec.endpoint = None;
        let local = hosts(&state);
        assert_eq!(
            (local[0].name.as_str(), local[0].state, local[0].kind),
            ("This computer", HostState::Probing, HostKind::Local)
        );
        state.hosts[0].spec.endpoint = Some("box:3737".into());
        assert_eq!(hosts(&state)[0].kind, HostKind::Remote);
    }
}

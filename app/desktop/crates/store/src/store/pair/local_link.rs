use crate::model::live::{HostSlot, LinkState, State};
use crate::store::{LinkRecovery, Store};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum LocalLink {
    Unfollowed,
    Live,
    Lost,
}

impl Store {
    pub fn local_link(&self) -> LocalLink {
        self.hub.read(link_of)
    }

    pub fn dial_local(&self) {
        let local = self
            .hub
            .read(|state| local_slot(state).map(|slot| slot.spec.id.clone()));
        if let Some(host) = local {
            self.fleet.redial(&host);
        }
    }

    pub fn local_recovery(&self) -> Option<LinkRecovery> {
        self.hub.read(|state| local_slot(state)?.outage.last())
    }
}

fn link_of(state: &State) -> LocalLink {
    match local_slot(state).map(|slot| slot.link) {
        None => LocalLink::Unfollowed,
        Some(LinkState::Live) => LocalLink::Live,
        Some(
            LinkState::Connecting
            | LinkState::Down
            | LinkState::UpdateRequired
            | LinkState::Unpaired,
        ) => LocalLink::Lost,
    }
}

fn local_slot(state: &State) -> Option<&HostSlot> {
    state.hosts.iter().find(|slot| slot.spec.endpoint.is_none())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::local_store;

    fn linked(
        data: &Store,
        link: LinkState,
    ) -> LocalLink {
        data.hub.edit(|state| state.link("local", link));
        data.local_link()
    }

    #[tokio::test]
    async fn a_stream_that_is_not_open_is_lost_until_it_opens_again() {
        let data = local_store(1);
        let cases = [
            (LinkState::Live, LocalLink::Live),
            (LinkState::Connecting, LocalLink::Lost),
            (LinkState::Down, LocalLink::Lost),
        ];
        let seen = cases.map(|(link, _)| (link, linked(&data, link)));
        assert_eq!(seen, cases);
        assert_eq!(data.local_recovery(), None, "not back yet");
        linked(&data, LinkState::Live);
        assert!(data.local_recovery().is_some());
        assert_eq!(local_store(0).local_link(), LocalLink::Unfollowed);
    }
}

use crate::error::Error;
use crate::model::live::held::{HostSlot, LinkState};
use crate::model::live::state::{Hub, State};
use crate::store::LinkRecovery;

#[derive(Debug, Default, PartialEq, Eq)]
pub(crate) enum Turn {
    #[default]
    First,
    Gone,
    On(LinkState, Option<LinkRecovery>),
}

impl Turn {
    pub(crate) async fn following(
        self,
        hub: &Hub,
        slot: impl Fn(&State) -> Option<&HostSlot>,
    ) -> Option<Self> {
        let next = hub.until(|state| self.passed_to(slot(state))).await;
        next.filter(|next| *next != Self::Gone)
    }

    pub(crate) fn unheard(
        self,
        error: &Error,
    ) -> Self {
        tracing::debug!(%error, "the host is asked again with its next connection");
        self
    }

    fn passed_to(
        &self,
        slot: Option<&HostSlot>,
    ) -> Option<Self> {
        let Some(slot) = slot else {
            return Some(Self::Gone);
        };
        let next = Self::On(slot.link, slot.outage.last());
        let answers = matches!(slot.link, LinkState::Live | LinkState::Unpaired);
        (answers && next != *self).then_some(next)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    const LINKS: [(LinkState, bool); 6] = [
        (LinkState::Down, false),
        (LinkState::Live, true),
        (LinkState::Live, false),
        (LinkState::Connecting, false),
        (LinkState::Live, true),
        (LinkState::Unpaired, true),
    ];

    #[test]
    fn a_host_is_asked_once_for_each_connection_and_not_once_it_is_gone() {
        let (mut state, _) = state();
        let mut turn = Turn::First;
        for (link, is_next) in LINKS {
            state.link("local", link);
            let next = turn.passed_to(state.hosts.first());
            assert_eq!(next.is_some(), is_next, "{link:?}");
            turn = next.unwrap_or(turn);
        }
        assert_eq!(turn.passed_to(None), Some(Turn::Gone));
    }
}

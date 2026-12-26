use std::time::Instant;

use crate::model::live::held::host::link_state::LinkState;
use crate::store::LinkRecovery;

#[derive(Debug, Default)]
pub(crate) struct Outage {
    since: Option<Instant>,
    last: Option<LinkRecovery>,
}

impl Outage {
    pub(crate) fn follow(
        &mut self,
        link: LinkState,
        now: Instant,
    ) {
        if link != LinkState::Live {
            self.since.get_or_insert(now);
            return;
        }
        let Some(since) = self.since.take() else {
            return;
        };
        self.last = Some(LinkRecovery {
            at: now,
            lasted: now.saturating_duration_since(since),
        });
    }

    pub(crate) fn last(&self) -> Option<LinkRecovery> {
        self.last
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    #[test]
    fn an_outage_is_measured_from_the_first_loss_to_the_link_that_ends_it() {
        let start = Instant::now();
        let at = |millis| start + Duration::from_millis(millis);
        let mut outage = Outage::default();
        outage.follow(LinkState::Live, at(0));
        assert_eq!(outage.last(), None, "nothing was lost");
        outage.follow(LinkState::Down, at(10));
        outage.follow(LinkState::Connecting, at(500));
        assert_eq!(outage.last(), None, "still lost");
        outage.follow(LinkState::Live, at(910));
        outage.follow(LinkState::Live, at(2000));
        let ended = LinkRecovery {
            at: at(910),
            lasted: Duration::from_millis(900),
        };
        assert_eq!(outage.last(), Some(ended));
    }
}

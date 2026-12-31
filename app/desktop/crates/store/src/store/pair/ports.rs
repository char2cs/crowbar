use std::time::Duration;

use crate::model::live::ChangeSignal;
use crate::model::live::HostDesk;
use crate::model::live::OutcomeSink;

pub struct Ports {
    pub desk: HostDesk,
    pub signal: ChangeSignal,
    pub outcome: OutcomeSink,
    pub longest_wait: Duration,
}

impl std::fmt::Debug for Ports {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter.debug_struct("Ports").finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::test_support::{LONGEST_WAIT, desk};

    #[test]
    fn the_wiring_debugs_without_its_parts() {
        let wiring = Ports {
            desk: desk(),
            signal: Arc::new(|| {}),
            outcome: Arc::new(|_| {}),
            longest_wait: LONGEST_WAIT,
        };
        assert_eq!(format!("{wiring:?}"), "Ports { .. }");
    }
}

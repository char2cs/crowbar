use std::fmt;

use journal::{Event, Level};

pub(crate) enum SupervisorEvent {
    StopUnconfirmed,
}

impl fmt::Display for SupervisorEvent {
    fn fmt(
        &self,
        f: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        match self {
            Self::StopUnconfirmed => {
                f.write_str("the supervision task ended without confirming the stop")
            },
        }
    }
}

impl Event for SupervisorEvent {
    fn source(&self) -> &'static str {
        "supervisor::supervisor"
    }

    fn name(&self) -> &'static str {
        match self {
            Self::StopUnconfirmed => "supervision_stop_unconfirmed",
        }
    }

    fn level(&self) -> Level {
        match self {
            Self::StopUnconfirmed => Level::Debug,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::events::assert_events;

    #[test]
    fn an_unconfirmed_stop_is_a_debug_line() {
        let said = "the supervision task ended without confirming the stop".to_owned();
        let event = SupervisorEvent::StopUnconfirmed;
        assert_events([(event, "supervision_stop_unconfirmed", Level::Debug, said)]);
    }
}

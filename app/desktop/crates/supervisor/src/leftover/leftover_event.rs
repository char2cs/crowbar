use std::fmt;
use std::io;

use journal::{Event, Level};
use rustix::process::Pid;

pub(super) enum LeftoverEvent<'a> {
    Ended { pid: Pid },
    Spared { pid: Pid },
    Unended { pid: Pid, error: &'a io::Error },
    Unclaimed { error: &'a io::Error },
}

impl fmt::Display for LeftoverEvent<'_> {
    fn fmt(
        &self,
        f: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        match self {
            Self::Ended { pid } => write!(f, "ended the backend left behind, pid {pid}"),
            Self::Spared { pid } => write!(f, "pid {pid} serves this home but was not left behind"),
            Self::Unended { pid, error } => {
                write!(f, "cannot end the backend left behind, pid {pid}: {error}")
            },
            Self::Unclaimed { error } => write!(f, "this home is not this instance's: {error}"),
        }
    }
}

impl Event for LeftoverEvent<'_> {
    fn source(&self) -> &'static str {
        "supervisor::leftover"
    }

    fn name(&self) -> &'static str {
        match self {
            Self::Ended { .. } => "leftover_daemon_ended",
            Self::Spared { .. } => "leftover_daemon_spared",
            Self::Unended { .. } => "leftover_daemon_unended",
            Self::Unclaimed { .. } => "home_unclaimed",
        }
    }

    fn level(&self) -> Level {
        match self {
            Self::Ended { .. } => Level::Info,
            Self::Spared { .. } | Self::Unclaimed { .. } => Level::Debug,
            Self::Unended { .. } => Level::Warn,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::events::assert_events;

    #[test]
    fn each_leftover_event_has_its_name_level_and_message() {
        let pid = Pid::from_raw(7).unwrap();
        let denied = io::Error::from(io::ErrorKind::PermissionDenied);
        assert_events([
            (
                LeftoverEvent::Ended { pid },
                "leftover_daemon_ended",
                Level::Info,
                "ended the backend left behind, pid 7".to_owned(),
            ),
            (
                LeftoverEvent::Spared { pid },
                "leftover_daemon_spared",
                Level::Debug,
                "pid 7 serves this home but was not left behind".to_owned(),
            ),
            (
                LeftoverEvent::Unended {
                    pid,
                    error: &denied,
                },
                "leftover_daemon_unended",
                Level::Warn,
                "cannot end the backend left behind, pid 7: permission denied".to_owned(),
            ),
            (
                LeftoverEvent::Unclaimed { error: &denied },
                "home_unclaimed",
                Level::Debug,
                "this home is not this instance's: permission denied".to_owned(),
            ),
        ]);
    }
}

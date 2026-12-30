use crate::relay::session::bridge::close::ending::Ending;

#[derive(Debug, Clone, Copy)]
pub(crate) enum Outcome {
    Upload(Ending),
    Download(Ending),
    Revoked,
}

impl Outcome {
    pub(crate) fn lost_upstream(self) -> bool {
        matches!(
            self,
            Self::Download(Ending::Gone | Ending::Idle | Ending::Protocol)
                | Self::Upload(Ending::Refused | Ending::Stalled)
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const CASES: [(Outcome, bool); 9] = [
        (Outcome::Download(Ending::Gone), true),
        (Outcome::Download(Ending::Protocol), true),
        (Outcome::Download(Ending::Idle), true),
        (Outcome::Upload(Ending::Refused), true),
        (Outcome::Upload(Ending::Stalled), true),
        (Outcome::Download(Ending::Closed), false),
        (Outcome::Download(Ending::Refused), false),
        (Outcome::Upload(Ending::Gone), false),
        (Outcome::Revoked, false),
    ];

    #[test]
    fn only_a_host_that_went_silent_or_away_is_a_lost_connection() {
        for (outcome, lost) in CASES {
            assert_eq!(outcome.lost_upstream(), lost, "{outcome:?}");
        }
    }
}

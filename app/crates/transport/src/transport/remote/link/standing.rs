use crate::transport::remote::link::host_link::HostLink;

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub(crate) struct Standing {
    pub(crate) link: Option<HostLink>,
    turns: u64,
    answers: u64,
}

impl Standing {
    pub(crate) fn answered(
        self,
        link: HostLink,
    ) -> Self {
        Self {
            answers: self.answers + 1,
            ..self.turned(link)
        }
    }

    pub(crate) fn failed(
        self,
        since: Self,
        link: HostLink,
    ) -> Self {
        if self != since {
            return self;
        }
        self.turned(link)
    }

    pub(crate) fn lost(
        self,
        since: Self,
    ) -> Self {
        if self.turns != since.turns {
            return self;
        }
        self.turned(HostLink::Reconnecting)
    }

    pub(crate) fn called_again(self) -> Self {
        Self {
            link: Some(HostLink::Reconnecting),
            turns: self.turns + 1,
            ..self
        }
    }

    fn turned(
        self,
        link: HostLink,
    ) -> Self {
        if self.link == Some(link) {
            return self;
        }
        Self {
            link: Some(link),
            turns: self.turns + 1,
            ..self
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Next = fn(Standing) -> Standing;

    const CASES: [(&str, Next, HostLink); 6] = [
        (
            "a failure since the last answer counts",
            |now| now.failed(now, HostLink::Unreachable),
            HostLink::Unreachable,
        ),
        (
            "a failure from before the last answer does not",
            |now| {
                now.answered(HostLink::Connected)
                    .failed(now, HostLink::Unreachable)
            },
            HostLink::Connected,
        ),
        (
            "a stream lost while others are answered counts",
            |now| now.answered(HostLink::Connected).lost(now),
            HostLink::Reconnecting,
        ),
        (
            "a stream lost with one that is back already does not",
            |now| now.lost(now).answered(HostLink::Connected).lost(now),
            HostLink::Connected,
        ),
        (
            "a failure from before the host was called again does not",
            |now| now.called_again().failed(now, HostLink::Unreachable),
            HostLink::Reconnecting,
        ),
        (
            "a refused key is an answer",
            |now| now.answered(HostLink::KeyRefused),
            HostLink::KeyRefused,
        ),
    ];

    #[test]
    fn only_what_is_still_true_changes_a_connected_host() {
        for (what, next, link) in CASES {
            let connected = Standing::default().answered(HostLink::Connected);
            assert_eq!(next(connected).link, Some(link), "{what}");
        }
    }
}

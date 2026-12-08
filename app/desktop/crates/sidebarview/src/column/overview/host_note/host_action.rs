use sidebar::{Command, Host, HostId, HostState, HostTone};
use ui::IconName;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum HostAction {
    Retry(HostId),
    Settings(HostId),
}

impl HostAction {
    pub(super) fn of(host: &Host) -> Option<Self> {
        if host.state == HostState::UpdateRequired {
            return None;
        }
        match host.state.tone() {
            HostTone::Offline => Some(Self::Retry(host.id.clone())),
            HostTone::NeedsAttention => Some(Self::Settings(host.id.clone())),
            HostTone::Online | HostTone::Unsettled => None,
        }
    }

    pub(crate) fn row(&self) -> (&'static str, IconName, &'static str) {
        match self {
            Self::Retry(_) => ("overview-retry", IconName::ArrowCounterClockwise, "Retry"),
            Self::Settings(_) => ("overview-host-settings", IconName::Gear, "Host settings"),
        }
    }

    pub(crate) fn command(&self) -> Command {
        match self {
            Self::Retry(host) => Command::RetryHost(host.clone()),
            Self::Settings(host) => Command::OpenHostSettings(host.clone()),
        }
    }
}

#[cfg(test)]
mod tests {
    use sidebar::HostKind;

    use super::*;

    fn devbox(state: HostState) -> Host {
        Host {
            id: HostId::from("devbox"),
            name: "devbox".into(),
            kind: HostKind::Remote,
            state,
            endpoint: None,
        }
    }

    #[test]
    fn only_a_host_out_of_reach_offers_something() {
        let id = HostId::from("devbox");
        let cases = [
            (HostState::Down, Some(Command::RetryHost(id.clone()))),
            (
                HostState::NeedsRepair,
                Some(Command::OpenHostSettings(id.clone())),
            ),
            (HostState::UpdateRequired, None),
            (HostState::Up, None),
            (HostState::Probing, None),
        ];
        for (state, wanted) in cases {
            let host = devbox(state);
            let offered = HostAction::of(&host).map(|action| action.command());
            assert_eq!(offered, wanted, "{state:?}");
        }
    }
}

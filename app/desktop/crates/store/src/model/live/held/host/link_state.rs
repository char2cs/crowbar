use sidebar::HostState;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(crate) enum LinkState {
    #[default]
    Connecting,
    Live,
    Down,
    UpdateRequired,
    Unpaired,
}

impl LinkState {
    pub(crate) fn host_state(self) -> HostState {
        match self {
            Self::Connecting => HostState::Probing,
            Self::Live => HostState::Up,
            Self::Down | Self::Unpaired => HostState::Down,
            Self::UpdateRequired => HostState::UpdateRequired,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_link_state_has_a_host_state() {
        assert_eq!(LinkState::Connecting.host_state(), HostState::Probing);
        assert_eq!(LinkState::Live.host_state(), HostState::Up);
        assert_eq!(LinkState::Down.host_state(), HostState::Down);
        assert_eq!(LinkState::Unpaired.host_state(), HostState::Down);
        assert_eq!(
            LinkState::UpdateRequired.host_state(),
            HostState::UpdateRequired
        );
    }
}

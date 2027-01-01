use sidebar::{Host, HostState, HostTone, ScopeSync};

use crate::catalog::source::Source;

#[derive(Debug, Clone)]
pub(crate) struct Computer {
    host: Option<Host>,
    spaces: ScopeSync,
}

impl Computer {
    pub(crate) fn shown(data: &dyn Source) -> Self {
        let shown = data.shown_host();
        let mut hosts = data.hosts().into_iter();
        let host = shown.and_then(|shown| hosts.find(|host| host.id == shown));
        let sync = host.as_ref().map(|host| data.sync_on(&host.id));
        Self {
            host,
            spaces: sync.unwrap_or(ScopeSync::Ready),
        }
    }

    pub(crate) fn host(&self) -> Option<&Host> {
        self.host.as_ref()
    }

    pub(crate) fn is_offline(&self) -> bool {
        self.tone() == Some(HostTone::Offline)
    }

    pub(crate) fn is_given_up(&self) -> bool {
        let is_called_again = |host: &Host| host.state == HostState::Down;
        self.is_offline() && !self.host.as_ref().is_some_and(is_called_again)
    }

    pub(crate) fn is_unpaired(&self) -> bool {
        self.tone() == Some(HostTone::NeedsAttention)
    }

    pub(crate) fn awaits_spaces(&self) -> bool {
        let may_answer = matches!(self.tone(), Some(HostTone::Online | HostTone::Unsettled));
        may_answer && self.spaces == ScopeSync::Pending
    }

    pub(crate) fn is_read(&self) -> bool {
        self.host.is_some() && self.spaces == ScopeSync::Ready
    }

    fn tone(&self) -> Option<HostTone> {
        self.host.as_ref().map(|host| host.state.tone())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::shell::{Shell, project};

    #[test]
    fn a_computer_is_waited_for_only_while_it_may_answer() {
        const CASES: [(HostState, ScopeSync, bool, bool); 5] = [
            (HostState::Up, ScopeSync::Ready, false, false),
            (HostState::Up, ScopeSync::Pending, false, true),
            (HostState::Down, ScopeSync::Pending, true, false),
            (HostState::Down, ScopeSync::Ready, true, false),
            (HostState::NeedsRepair, ScopeSync::Pending, false, false),
        ];
        for (state, sync, is_offline, awaits) in CASES {
            let shell = Shell::new(vec![(project("here", "home"), Vec::new())]);
            shell.is(state);
            shell.sync.replace(sync);
            let computer = Computer::shown(&shell);
            let told = (computer.is_offline(), computer.awaits_spaces());
            assert_eq!(told, (is_offline, awaits), "{state:?} {sync:?}");
            assert_eq!(computer.is_unpaired(), state == HostState::NeedsRepair);
        }
    }
}

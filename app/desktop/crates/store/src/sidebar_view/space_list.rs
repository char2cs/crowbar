use sidebar::{Host, HostChoice, HostId, HostSpaces, Project, ScopeSync, SpaceList};

use crate::reads;
use crate::sidebar_view::SidebarView;
use crate::sidebar_view::hosts as host_reads;

impl HostSpaces for SidebarView {
    fn sync_on(
        &self,
        host: &HostId,
    ) -> ScopeSync {
        self.hub.read(|state| reads::sync_on(state, host.as_str()))
    }

    fn projects_on(
        &self,
        host: &HostId,
    ) -> Vec<Project> {
        self.hub
            .read(|state| reads::projects_on(state, host.as_str()))
    }
}

impl SpaceList for SidebarView {
    fn projects(&self) -> Vec<Project> {
        self.hub.read(reads::projects)
    }

    fn revision(&self) -> Option<u64> {
        Some(self.hub.revision())
    }
}

impl HostChoice for SidebarView {
    fn hosts(&self) -> Vec<Host> {
        self.hub.read(host_reads::hosts)
    }

    fn shown_host(&self) -> Option<HostId> {
        self.hub.read(host_reads::shown_host)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use sidebar::{HostChoice as _, HostId, HostSpaces as _, ScopeSync, SpaceList as _};

    use crate::live::{HostSlot, HostSpec, Hub, LinkState, SettingsSlot};
    use crate::reads;
    use crate::sidebar_view::SidebarView;
    use crate::test_support::state;

    fn down_remote(client: daemonapi::Client) -> HostSlot {
        let spec = HostSpec {
            id: "box".into(),
            name: "box".into(),
            endpoint: Some("box:3737".into()),
        };
        let mut slot = HostSlot::new(spec, client);
        slot.link = LinkState::Down;
        slot
    }

    #[test]
    fn a_host_lists_its_spaces_whether_or_not_it_is_shown() {
        let (mut state, _) = state();
        state.add_host(down_remote(state.hosts[0].client.clone()));
        let shown = reads::projects(&state);
        state.spaces.show_host("box");
        let view = SidebarView::new(Hub::new(state, Arc::new(|| {})), SettingsSlot::default());
        let listed = |host: &str| view.projects_on(&HostId::from(host));
        assert_ne!(shown, Vec::new());
        assert_eq!((listed("local"), listed("box")), (shown, Vec::new()));
        let synced = |host: &str| view.sync_on(&HostId::from(host));
        let both = (synced("local"), synced("box"));
        assert_eq!(both, (ScopeSync::Ready, ScopeSync::Pending));
        assert_eq!(view.projects(), Vec::new());
    }

    #[test]
    fn a_chosen_host_that_is_down_is_shown_though_it_lists_no_space() {
        let (mut state, _) = state();
        state.add_host(down_remote(state.hosts[0].client.clone()));
        state.spaces.show_host("box");
        let view = SidebarView::new(Hub::new(state, Arc::new(|| {})), SettingsSlot::default());
        let shown = (view.shown_host(), view.projects().len());
        assert_eq!(shown, (Some(HostId::from("box")), 0));
    }
}

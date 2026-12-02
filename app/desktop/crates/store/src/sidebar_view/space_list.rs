use sidebar::{Host, HostChoice, HostId, HostSpaces, Project, ProjectId, ScopeSync, SpaceList};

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

    fn projects_among(
        &self,
        leading: usize,
        named: &[ProjectId],
    ) -> Vec<Project> {
        self.hub
            .read(|state| reads::projects_among(state, leading, named))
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

    use daemonapi::Frame;
    use sidebar::{HostChoice as _, HostId, HostSpaces as _, ProjectId, ScopeSync, SpaceList as _};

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

    fn project_frame(at: usize) -> Frame {
        Frame::Entity {
            scope: "projects".into(),
            kind: "project".into(),
            id: format!("bulk-{at}"),
            v: 1,
            data: serde_json::from_str(&format!(
                r#"{{"id":"bulk-{at}","name":"Bulk {at}","order":{}}}"#,
                at + 1
            ))
            .ok(),
            gone: false,
        }
    }

    #[test]
    fn a_crowd_of_spaces_is_read_only_as_far_as_asked() {
        let (mut state, _) = state();
        for at in 0..500 {
            state.apply("local", project_frame(at));
        }
        let view = SidebarView::new(Hub::new(state, Arc::new(|| {})), SettingsSlot::default());
        let all = view.projects();
        assert_eq!(all.len(), 501);
        let far = all[400].id.clone();
        let asked = view.projects_among(3, std::slice::from_ref(&far));
        let ids: Vec<&ProjectId> = asked.iter().map(|project| &project.id).collect();
        assert_eq!(ids, [&all[0].id, &all[1].id, &all[2].id, &far]);
        assert_eq!(view.projects_among(all.len(), &[]), all);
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

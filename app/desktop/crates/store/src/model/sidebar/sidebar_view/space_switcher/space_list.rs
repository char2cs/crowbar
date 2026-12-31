use sidebar::{Host, HostChoice, HostId, HostSpaces, Project, ProjectId, ScopeSync, SpaceList};

use crate::model::sidebar::reads;
use crate::model::sidebar::sidebar_view::SidebarView;
use crate::model::sidebar::sidebar_view::space_switcher::hosts as host_reads;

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
    ) -> (Vec<Project>, usize) {
        self.hub
            .read(|state| reads::projects_among(state, leading, named))
    }

    fn revision(&self) -> Option<u64> {
        Some(self.hub.revision())
    }
}

impl HostChoice for SidebarView {
    fn hosts(&self) -> Vec<Host> {
        self.hub
            .read(|state| host_reads::hosts(state, self.unpaired))
    }

    fn shown_host(&self) -> Option<HostId> {
        self.hub.read(host_reads::shown_host)
    }
}

#[cfg(test)]
mod tests {
    use crate::model::live::Follower;
    use std::sync::Arc;

    use daemonapi::Frame;
    use sidebar::{HostChoice as _, HostId, HostSpaces as _, ProjectId, ScopeSync, SpaceList as _};

    use crate::model::live::{HostSlot, HostSpec, Hub, LinkState, SettingsSlot};
    use crate::model::sidebar::reads;
    use crate::model::sidebar::sidebar_view::SidebarView;
    use crate::test_support::state;

    fn down_remote(client: daemonapi::Client) -> HostSlot {
        let spec = HostSpec {
            id: "box".into(),
            name: "box".into(),
            endpoint: Some("box:3737".into()),
        };
        let mut slot = crate::test_support::slot_on(spec, client);
        slot.link = LinkState::Down;
        slot
    }

    #[test]
    fn a_shown_host_that_is_down_lists_no_space_while_the_other_host_still_lists_its_own() {
        let (mut state, _) = state();
        state.add_host(down_remote(state.hosts[0].client.clone()));
        let shown = reads::projects(&state);
        state.spaces.show_host("box");
        let view = SidebarView::new(
            Hub::new(state, Arc::new(|| {})),
            (SettingsSlot::default(), Follower::MAIN),
        );
        let listed = |host: &str| view.projects_on(&HostId::from(host));
        assert_ne!(shown, Vec::new());
        assert_eq!((listed("local"), listed("box")), (shown, Vec::new()));
        let synced = |host: &str| view.sync_on(&HostId::from(host));
        let both = (synced("local"), synced("box"));
        assert_eq!(both, (ScopeSync::Ready, ScopeSync::Pending));
        assert_eq!(view.projects(), Vec::new());
        assert_eq!(view.shown_host(), Some(HostId::from("box")));
    }

    fn project_frame(at: usize) -> Frame {
        Frame::Entity {
            scope: "spaces".into(),
            kind: "space".into(),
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
        let view = SidebarView::new(
            Hub::new(state, Arc::new(|| {})),
            (SettingsSlot::default(), Follower::MAIN),
        );
        let all = view.projects();
        assert_eq!(all.len(), 501);
        let far = all[400].id.clone();
        let (asked, total) = view.projects_among(3, std::slice::from_ref(&far));
        assert_eq!(total, 501);
        let ids: Vec<&ProjectId> = asked.iter().map(|project| &project.id).collect();
        assert_eq!(ids, [&all[0].id, &all[1].id, &all[2].id, &far]);
        assert_eq!(view.projects_among(all.len(), &[]).0, all);
    }
}

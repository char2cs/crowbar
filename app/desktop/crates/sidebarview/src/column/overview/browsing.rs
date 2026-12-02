use gpui::{Context, Point};
use sidebar::{HostId, Project, ProjectId};
use ui::Motion;

use crate::panels::Listed;
use crate::sidebar::Sidebar;

impl Sidebar {
    pub(super) fn browsed_host(&self) -> Option<HostId> {
        let browsed = self.overview.as_ref()?.browsed.as_ref()?;
        let elsewhere = self.data.shown_host().as_ref() != Some(browsed);
        elsewhere.then(|| browsed.clone())
    }

    pub(super) fn viewed_host(&self) -> Option<HostId> {
        self.browsed_host().or_else(|| self.data.shown_host())
    }

    pub(super) fn browse(
        &mut self,
        host: HostId,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(overview) = self.overview.as_mut() {
            overview.browsed = Some(host);
            overview.lone.set_offset(Point::default());
        }
        self.fade_in(cx);
    }

    pub(super) fn fade_in(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let at = (self.clock.now(), Motion::of(cx));
        if let Some(overview) = self.overview.as_mut() {
            overview.fade_in(at);
        }
        cx.notify();
    }

    pub(super) fn viewed_spaces(&mut self) -> Listed {
        let Some(host) = self.browsed_host() else {
            return self.listed();
        };
        self.spaces_on(Some(host))
    }

    pub(crate) fn viewed_space(
        &mut self,
        id: &ProjectId,
    ) -> Option<Project> {
        let spaces = self.viewed_spaces();
        let mut projects = spaces.iter().map(|(project, _)| project);
        projects.find(|project| &project.id == id).cloned()
    }
}

#[cfg(test)]
mod tests {
    use sidebar::HostId;
    use ui::Motion;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn a_browsed_space_is_known_by_its_host_until_the_view_closes(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        recorder.lend("devbox", "far");
        sidebar.update(cx, Sidebar::data_changed);
        let host_of_far = |this: &mut Sidebar| {
            let found = this.viewed_space(&ProjectId::from("far"));
            found.map(|project| project.host)
        };
        sidebar.update_in(cx, |this, window, cx| {
            this.open_overview(window, cx);
            assert_eq!(host_of_far(this), None, "not browsing yet");
            this.browse(HostId::from("devbox"), cx);
            assert_eq!(host_of_far(this), Some(HostId::from("devbox")));
            this.close_overview(cx);
            assert_eq!(host_of_far(this), None, "forgotten");
        });
    }
}

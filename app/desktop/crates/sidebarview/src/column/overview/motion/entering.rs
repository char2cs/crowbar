use gpui::Context;
use sidebar::{Command, HostId, Project, ProjectId};
use ui::Motion;

use crate::sidebar::Sidebar;

impl Sidebar {
    pub(in crate::column::overview) fn enter_host(
        &mut self,
        host: HostId,
        cx: &mut Context<'_, Self>,
    ) {
        self.close_overview(cx);
        if self.data.shown_host().as_ref() != Some(&host) {
            self.send(Command::SelectHost(host), cx);
        }
    }

    pub(in crate::column::overview) fn fade_in(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let at = (self.clock.now(), Motion::of(cx));
        if let Some(overview) = self.overview.as_mut() {
            overview.fade_in(at);
        }
        cx.notify();
    }

    pub(crate) fn viewed_space(
        &mut self,
        id: &ProjectId,
    ) -> Option<Project> {
        let spaces = self.listed();
        let mut projects = spaces.iter().map(|(project, _)| project);
        projects.find(|project| &project.id == id).cloned()
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::plain;
    use gpui::{Entity, VisualTestContext};
    use sidebar::{HostId, Nesting, Row, RowKind};
    use ui::Motion;

    use crate::sidebar::Sidebar;
    use crate::test_support::Recorder;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn entering_a_host_selects_it_unless_it_is_the_shown_one(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        sidebar.update(cx, |this, cx| {
            this.enter_host(HostId::from("local"), cx);
            assert_eq!(recorder.sent(), vec![]);
            this.enter_host(HostId::from("devbox"), cx);
        });
        let entered = Command::SelectHost(HostId::from("devbox"));
        assert_eq!(recorder.sent(), vec![entered]);
    }

    fn enter_and_list(
        recorder: &Recorder,
        (sidebar, cx): (&Entity<Sidebar>, &mut VisualTestContext),
        host: &str,
    ) {
        sidebar.update(cx, |this, cx| this.enter_host(HostId::from(host), cx));
        recorder.show_host(host);
        sidebar.update(cx, |this, _| {
            this.listed.clear();
            this.listed();
        });
    }

    #[gpui::test]
    fn a_fold_on_a_host_survives_entering_another_host_and_coming_back(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let mut repo = Row::new("box-repo", RowKind::Folder, 0, "box");
        repo.nesting = Nesting::Parent;
        recorder.lend("devbox", "box");
        recorder.fill(
            "box",
            vec![repo, Row::new("box-thread", RowKind::Chat, 1, "Fix")],
        );
        let enter = |host: &str, cx: &mut VisualTestContext| {
            enter_and_list(&recorder, (&sidebar, cx), host);
        };
        enter("devbox", cx);
        sidebar.update(cx, |this, _| {
            this.tree.toggle_fold(&plain("box-repo"));
        });
        enter("local", cx);
        enter("devbox", cx);
        let folded = sidebar.read_with(cx, |this, _| this.preferences().folded);
        assert_eq!(folded, ["box-repo"]);
        let sent = |host: &str| Command::SelectHost(HostId::from(host));
        assert_eq!(
            recorder.sent(),
            vec![sent("devbox"), sent("local"), sent("devbox")]
        );
    }
}

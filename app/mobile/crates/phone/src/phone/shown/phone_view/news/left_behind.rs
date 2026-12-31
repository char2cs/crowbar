use std::slice::from_ref;

use gpui::Context;
use sidebar::{HostId, ProjectId, ScopeSync};

use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn close_what_was_deleted_meanwhile(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.work.unheard.is_empty() {
            return;
        }
        let hosts = self.ports.places.hosts().into_iter();
        let hosts: Vec<HostId> = hosts.map(|host| host.id).collect();
        let mut gone = Vec::new();
        let mut unheard = std::mem::take(&mut self.work.unheard);
        unheard.retain(|(space, row)| {
            let listed = self.is_listed(&hosts, (space, row));
            gone.extend((listed == Some(false)).then(|| row.clone()));
            listed.is_none()
        });
        self.work.unheard = unheard;
        if gone.is_empty() {
            return;
        }
        self.work
            .desk
            .update(cx, |desk, cx| desk.close_threads(&gone, cx));
        self.keep_the_tabs(cx);
    }

    fn is_listed(
        &self,
        hosts: &[HostId],
        (space, row): (&str, &str),
    ) -> Option<bool> {
        let space = ProjectId::from(space);
        let owner = hosts.iter().find(|host| self.has_space(host, &space));
        let asked = owner.map_or(hosts, from_ref);
        let is_read = |host: &HostId| self.ports.places.sync_on(host) == ScopeSync::Ready;
        let is_known = !asked.is_empty() && asked.iter().all(is_read);
        is_known.then(|| asked.iter().any(|host| self.has_row(host, row)))
    }

    pub(crate) fn has_space(
        &self,
        host: &HostId,
        space: &ProjectId,
    ) -> bool {
        let spaces = self.ports.places.projects_on(host);
        spaces.iter().any(|listed| &listed.id == space)
    }

    fn has_row(
        &self,
        host: &HostId,
        row: &str,
    ) -> bool {
        let spaces = self.ports.places.projects_on(host).into_iter();
        let mut rows = spaces.flat_map(|space| self.ports.places.tree(&space.id).rows);
        rows.any(|listed| listed.id.as_str() == row)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;

    use crate::phone::route::Route;
    use crate::phone::route::keeping::tabs::kept_tabs;
    use crate::phone::shown::test_support::opened::{Opened, open_with};

    const LEAVE: &str = r#"{"kind":"leave"}"#;

    fn closed_with(
        cx: &mut TestAppContext,
        (space, thread): (&str, &str),
    ) -> Opened {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread((space, thread));
        let mut opened = open_with(cx, (route, px(402.0)), DemoShell::loading());
        opened.at_the_desk(|desk, cx| desk.open_file("a.rs", cx));
        opened.tell(LEAVE);
        opened
    }

    #[gpui::test]
    fn the_tabs_of_a_thread_deleted_meanwhile_go_once_its_computer_is_read(
        cx: &mut TestAppContext
    ) {
        type Case = ((&'static str, &'static str), fn() -> DemoShell, usize);
        const CASES: [Case; 7] = [
            (("inv", "chat"), DemoShell::rich, 2),
            (("inv", "gone"), DemoShell::rich, 0),
            (("inv", "gone"), DemoShell::loading, 2),
            (("website", "chat"), DemoShell::rich, 2),
            (("a gone space", "gone"), DemoShell::rich, 2),
            (("a gone space", "gone"), DemoShell::reference, 0),
            (("inv", "gone"), DemoShell::showing_down_host, 2),
        ];
        for (thread, shell, left) in CASES {
            let closed = closed_with(cx, thread);
            let again = closed.open_again_with(cx, shell());
            assert_eq!(kept_tabs(&*again.shelf).pane_count(), left, "{thread:?}");
        }
    }

    #[gpui::test]
    fn the_tabs_go_although_the_web_pages_come_late(cx: &mut TestAppContext) {
        let mut closed = closed_with(cx, ("inv", "gone"));
        closed.press("back-thread");
        closed.tell(LEAVE);
        let mut again = closed.begin_again_with(cx, DemoShell::rich());
        assert_eq!((again.rested(), again.web.live()), (0, 0));
        assert_eq!(kept_tabs(&*again.shelf).pane_count(), 0);
        again.settle();
        again.frame();
        again.tell(LEAVE);
        assert_eq!(kept_tabs(&*again.shelf).pane_count(), 0, "none came back");
        assert_eq!((again.rested(), again.web.live()), (1, 1));
    }
}

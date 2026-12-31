use gpui::{Context, Window};
use sidebar::{Host, HostTone, ProjectId, ScopeSync};
use stageview::RailHosts;

use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn follow(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let hosts = self.ports.places.hosts();
        self.go_where_the_host_was_left(window, cx);
        self.forget_unpaired(&hosts);
        self.threads.update(cx, threadview::View::refresh);
        self.keep_the_place(cx);
        self.leave_a_gone_thread(window, cx);
        self.tell_of_a_lost_host(window, cx);
        self.keep_the_draft_in_place(cx);
        self.feed_the_pages(cx);
        self.show_the_thread(cx);
        self.say_shortcuts();
        self.wear_the_chosen_look(window, cx);
        let space = self.ports.places.active_project();
        let space = space.as_ref().map(ProjectId::as_str);
        let theme = self.ports.hosts.theme(space);
        let chosen = self.ports.places.shown_host();
        let hosts = RailHosts { hosts, chosen };
        self.stage.update(cx, |stage, cx| {
            stage.show_hosts(hosts, cx);
            stage.wear(theme, window, cx);
        });
        if let Some(arrival) = &self.arrival {
            arrival.refresh(cx);
        }
        self.welcome_the_first_host(window, cx);
        cx.notify();
    }

    pub(crate) fn chosen_host(&self) -> Option<Host> {
        let shown = self.ports.places.shown_host()?;
        let hosts = self.ports.places.hosts();
        hosts.into_iter().find(|host| host.id == shown)
    }

    pub(crate) fn is_loading(&self) -> bool {
        self.chosen_host().is_some_and(|host| {
            let is_coming = matches!(host.state.tone(), HostTone::Online | HostTone::Unsettled);
            is_coming && self.ports.places.sync_on(&host.id) == ScopeSync::Pending
        })
    }

    pub(crate) fn leave_a_gone_thread(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(thread) = self.route.thread().cloned() else {
            return;
        };
        let space = ProjectId::from(thread.space.as_str());
        let tree = self.ports.places.tree(&space);
        let is_listed = tree.rows.iter().any(|row| row.id.as_str() == thread.id);
        self.awaited.take_if(|_| is_listed);
        let is_to_come = self.is_composed(&thread.id, cx) || self.awaited.is_some();
        let is_read = tree.sync == ScopeSync::Ready || self.is_space_gone(&space);
        let is_gone = is_read && !is_listed && !is_to_come;
        if is_gone {
            self.leave_the_thread(window, cx);
        }
    }

    fn is_space_gone(
        &self,
        space: &ProjectId,
    ) -> bool {
        let Some(host) = self.ports.places.shown_host() else {
            return false;
        };
        let is_read = self.ports.places.sync_on(&host) == ScopeSync::Ready;
        let mut spaces = self.ports.places.projects_on(&host).into_iter();
        is_read && spaces.all(|listed| &listed.id != space)
    }

    fn forget_unpaired(
        &mut self,
        hosts: &[Host],
    ) {
        let paired: Vec<&str> = hosts.iter().map(|host| host.id.as_str()).collect();
        self.go(|route| route.forget_all_but(&paired));
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open_with;

    #[gpui::test]
    fn the_store_leads_and_the_place_is_kept_for_what_is_paired(cx: &mut TestAppContext) {
        let mut route = Route::default();
        for host in ["unpaired", "devbox"] {
            route.enter_host(host);
            route.open_thread(("site", "t9"));
        }
        let opened = open_with(cx, (route, px(402.0)), DemoShell::rich());
        let mut found = opened.route();
        assert_eq!((found.host(), found.thread_id()), (Some("local"), None));
        for (host, thread) in [("devbox", Some("t9")), ("unpaired", None)] {
            found.enter_host(host);
            assert_eq!(found.thread_id(), thread, "{host}");
        }
    }

    #[gpui::test]
    fn a_thread_that_is_gone_is_left_once_its_space_is_read(cx: &mut TestAppContext) {
        type Case = (&'static str, fn() -> DemoShell, bool);
        const CASES: [Case; 4] = [
            ("chat", DemoShell::rich, true),
            ("gone", DemoShell::rich, false),
            ("gone", DemoShell::loading, true),
            ("draft-1", DemoShell::rich, false),
        ];
        for (thread, shell, stays) in CASES {
            let mut route = Route::default();
            route.enter_host("local");
            route.open_thread(("inv", thread));
            let mut opened = open_with(cx, (route, px(402.0)), shell());
            opened.settle();
            let left = stays.then_some(thread);
            assert_eq!(opened.route().thread_id(), left, "{thread}");
            let slid = opened.window.debug_bounds("page-thread").is_some();
            assert_eq!(slid, stays, "{thread}");
        }
    }

    #[gpui::test]
    fn a_thread_is_left_with_its_space_once_the_host_is_read(cx: &mut TestAppContext) {
        for (shell, stays) in [(DemoShell::rich(), false), (DemoShell::loading(), true)] {
            let mut route = Route::default();
            route.enter_host("local");
            route.open_thread(("a gone space", "chat"));
            let mut opened = open_with(cx, (route, px(402.0)), shell);
            opened.settle();
            assert_eq!(opened.route().thread_id().is_some(), stays);
        }
    }

    #[gpui::test]
    fn a_new_thread_is_awaited_and_left_when_it_goes_again(cx: &mut TestAppContext) {
        let mut opened = open_with(cx, (Route::default(), px(402.0)), DemoShell::rich());
        opened.hear_outcome("new");
        opened.change();
        assert_eq!(
            opened.route().thread_id(),
            Some("new"),
            "it is still to come"
        );
        opened.hear_outcome("chat");
        opened.remove("chat");
        assert_eq!(opened.route().thread_id(), None);
    }

    #[gpui::test]
    fn a_phone_without_a_host_is_welcomed_and_shows_nothing_else(cx: &mut TestAppContext) {
        let mut opened = open_with(cx, (Route::default(), px(402.0)), DemoShell::rich());
        assert!(opened.button_at().is_some());
        opened.unpair();
        opened.settle();
        assert_eq!(opened.part_label("connect"), "Connect your computer");
        assert!(opened.window.debug_bounds("page-threads").is_none());
        assert_eq!((opened.button_at(), opened.shortcuts()), (None, vec![]));
    }
}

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
        self.tell_of_a_lost_host(window, cx);
        self.say_shortcuts();
        let space = self.ports.places.active_project();
        let space = space.as_ref().map(ProjectId::as_str);
        let theme = self.ports.hosts.theme(space);
        let cover = hosts.is_empty().then(|| self.cover.clone().into());
        let chosen = self.ports.places.shown_host();
        let hosts = RailHosts { hosts, chosen };
        self.stage.update(cx, |stage, cx| {
            stage.show_hosts(hosts, cx);
            stage.cover(cover, cx);
            stage.wear(theme, window, cx);
        });
        cx.notify();
    }

    pub(super) fn chosen_host(&self) -> Option<Host> {
        let shown = self.ports.places.shown_host()?;
        let hosts = self.ports.places.hosts();
        hosts.into_iter().find(|host| host.id == shown)
    }

    pub(super) fn is_loading(&self) -> bool {
        self.chosen_host().is_some_and(|host| {
            let is_coming = matches!(host.state.tone(), HostTone::Online | HostTone::Unsettled);
            is_coming && self.ports.places.sync_on(&host.id) == ScopeSync::Pending
        })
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
    fn a_phone_without_a_host_shows_the_word_mark(cx: &mut TestAppContext) {
        let mut opened = open_with(cx, (Route::default(), px(402.0)), DemoShell::rich());
        opened.unpair();
        assert!(opened.window.debug_bounds("word-mark").is_some());
        assert!(opened.window.debug_bounds("page-threads").is_none());
    }
}

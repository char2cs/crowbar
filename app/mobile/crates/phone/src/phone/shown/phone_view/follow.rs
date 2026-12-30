use gpui::{Context, Window};
use sidebar::{Command, Host, HostId, HostTone, ProjectId, ScopeSync};
use stageview::RailHosts;

use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn follow(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let hosts = self.ports.places.hosts();
        self.lead_to_a_host(&hosts, window, cx);
        self.lead_to_a_space(window, cx);
        self.tell_of_a_lost_host(window, cx);
        self.say_shortcuts();
        let theme = self.ports.hosts.theme(self.route.space());
        let cover = hosts.is_empty().then(|| self.cover.clone().into());
        let chosen = self.route.host().map(HostId::from);
        let hosts = RailHosts { hosts, chosen };
        self.stage.update(cx, |stage, cx| {
            stage.show_hosts(hosts, cx);
            stage.cover(cover, cx);
            stage.wear(theme, window, cx);
        });
        cx.notify();
    }

    pub(super) fn chosen_host(&self) -> Option<Host> {
        let chosen = self.route.host()?;
        let hosts = self.ports.places.hosts();
        hosts.into_iter().find(|host| host.id.as_str() == chosen)
    }

    pub(super) fn is_loading(&self) -> bool {
        self.chosen_host().is_some_and(|host| {
            let is_coming = matches!(host.state.tone(), HostTone::Online | HostTone::Unsettled);
            is_coming && self.ports.places.sync_on(&host.id) == ScopeSync::Pending
        })
    }

    fn lead_to_a_host(
        &mut self,
        hosts: &[Host],
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let is_paired = |id: &str| hosts.iter().any(|host| host.id.as_str() == id);
        let is_known = self.route.host().is_some_and(is_paired);
        if let Some(first) = hosts.first().filter(|_| !is_known) {
            self.enter_host(&first.id, window, cx);
        }
        let host = self.route.host().filter(|host| is_paired(host));
        let host = host.map(HostId::from);
        let is_behind = host != self.ports.places.shown_host();
        if let Some(host) = host.filter(|_| is_behind) {
            self.ports.ask(Command::SelectHost(host));
        }
    }

    fn lead_to_a_space(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(host) = self.route.host().map(HostId::from) else {
            return;
        };
        let active = self.ports.places.active_project();
        let wanted = self.route.space().map(ProjectId::from);
        let listed = self.ports.places.projects_on(&host);
        let wanted = wanted.filter(|space| listed.iter().any(|project| project.id == *space));
        if let Some(space) = wanted {
            return self.lead_the_desk(space, active.as_ref());
        }
        let is_read = self.ports.places.sync_on(&host) == ScopeSync::Ready;
        let Some(space) = active.filter(|_| is_read) else {
            return;
        };
        self.go(|route| route.enter_space(space.as_str()));
        let level = self.route.level();
        self.stage
            .update(cx, |stage, cx| stage.open_level(level, window, cx));
    }

    fn lead_the_desk(
        &self,
        space: ProjectId,
        active: Option<&ProjectId>,
    ) {
        if active != Some(&space) {
            self.ports.ask(Command::SelectProject(space));
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open_with;

    fn at(
        host: &str,
        space: &str,
    ) -> Route {
        let mut route = Route::default();
        route.enter_host(host);
        route.enter_space(space);
        route
    }

    #[gpui::test]
    fn the_route_leads_and_falls_back_to_what_is_there(cx: &mut TestAppContext) {
        type Case = (
            Route,
            fn() -> DemoShell,
            (&'static str, Option<&'static str>),
        );
        let cases: [Case; 5] = [
            (Route::default(), DemoShell::rich, ("local", Some("inv"))),
            (
                at("local", "website"),
                DemoShell::rich,
                ("local", Some("website")),
            ),
            (at("local", "gone"), DemoShell::rich, ("local", Some("inv"))),
            (
                at("unpaired", "inv"),
                DemoShell::rich,
                ("local", Some("inv")),
            ),
            (
                at("local", "later"),
                DemoShell::loading,
                ("local", Some("later")),
            ),
        ];
        for (route, shell, (host, space)) in cases {
            let opened = open_with(cx, (route.clone(), px(402.0)), shell());
            let found = opened.route();
            assert_eq!(
                (found.host(), found.space()),
                (Some(host), space),
                "{route:?}"
            );
        }
    }

    #[gpui::test]
    fn the_desk_follows_the_route(cx: &mut TestAppContext) {
        let opened = open_with(cx, (at("local", "website"), px(402.0)), DemoShell::rich());
        assert!(opened.asked(&Command::SelectProject(ProjectId::from("website"))));
        let opened = open_with(cx, (at("devbox", "x"), px(402.0)), DemoShell::rich());
        assert!(opened.asked(&Command::SelectHost(HostId::from("devbox"))));
    }

    #[gpui::test]
    fn a_phone_without_a_host_shows_the_word_mark(cx: &mut TestAppContext) {
        let mut opened = open_with(cx, (Route::default(), px(402.0)), DemoShell::rich());
        opened.unpair();
        assert!(opened.window.debug_bounds("word-mark").is_some());
        assert!(opened.window.debug_bounds("page-threads-0").is_none());
    }
}

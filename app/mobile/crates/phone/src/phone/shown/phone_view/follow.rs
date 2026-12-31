use gpui::{Context, Window};
use sidebar::{Command, Host, HostId, HostTone, ProjectId, ScopeSync};
use stageview::RailHosts;
use store::DraftThread;

use crate::phone::route::Route;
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
        self.leave_what_is_gone(window, cx);
        self.tell_of_a_lost_host(window, cx);
        self.say_shortcuts();
        self.wear_the_chosen_look(window, cx);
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
        self.turn(|route| route.enter_space(space.as_str()), window, cx);
    }

    fn leave_what_is_gone(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(space) = self.route.space().map(ProjectId::from) else {
            return;
        };
        let tree = self.ports.places.tree(&space);
        if tree.sync != ScopeSync::Ready {
            return;
        }
        let is_listed = |id: &str| tree.rows.iter().any(|row| row.id.as_str() == id);
        self.awaited.take_if(|thread| is_listed(thread));
        let awaited = self.awaited.clone();
        let is_to_come = |id: &str| DraftThread::is_draft(id) || awaited.as_deref() == Some(id);
        let is_there = |id: &str| is_listed(id) || is_to_come(id);
        self.turn(|route| route.leave_what_is_gone(is_there), window, cx);
    }

    fn turn(
        &mut self,
        change: impl FnOnce(&mut Route),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let before = (self.route.page(), self.route.level());
        self.go(change);
        let (page, level) = (self.route.page(), self.route.level());
        if before.1 != level {
            self.stage
                .update(cx, |stage, cx| stage.open_level(level, window, cx));
        }
        if before.0 != page {
            self.stage
                .update(cx, |stage, cx| stage.open(page, window, cx));
        }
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
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;
    use stage::Page;

    use super::*;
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
        assert!(opened.window.debug_bounds("page-threads").is_none());
    }

    fn deep(
        folders: &[&str],
        thread: &str,
    ) -> Route {
        let mut route = at("local", "inv");
        for folder in folders {
            route.enter_folder(folder);
        }
        route.open_thread(thread);
        route
    }

    #[gpui::test]
    fn what_is_gone_is_left_once_the_space_is_read(cx: &mut TestAppContext) {
        type Left = (&'static [&'static str], &'static str);
        type Case = (Left, fn() -> DemoShell, (u16, Option<&'static str>));
        const CASES: [Case; 6] = [
            ((&["demo"], "chat"), DemoShell::rich, (1, Some("chat"))),
            ((&["demo"], "gone"), DemoShell::rich, (1, None)),
            (
                (&["demo", "gone"], "chat"),
                DemoShell::rich,
                (1, Some("chat")),
            ),
            ((&["gone", "demo"], "gone"), DemoShell::rich, (0, None)),
            ((&["gone"], "gone"), DemoShell::loading, (1, Some("gone"))),
            ((&[], "draft-1"), DemoShell::rich, (0, Some("draft-1"))),
        ];
        for ((folders, thread), shell, (level, left)) in CASES {
            let route = deep(folders, thread);
            let mut opened = open_with(cx, (route, px(402.0)), shell());
            opened.wait(Duration::from_secs(5));
            let route = opened.route();
            assert_eq!((route.level(), route.thread()), (level, left), "{thread}");
            let page = left.map_or(Page::Threads, |_| Page::Thread);
            assert_eq!(opened.standing().0, page, "{folders:?} {thread}");
            let slid = opened.window.debug_bounds("page-thread").is_some();
            assert_eq!(slid, left.is_some(), "{folders:?} {thread}");
        }
    }

    #[gpui::test]
    fn a_new_thread_is_awaited_and_left_when_it_goes_again(cx: &mut TestAppContext) {
        let mut opened = open_with(cx, (at("local", "inv"), px(402.0)), DemoShell::rich());
        opened.hear_outcome("new");
        opened.change();
        assert_eq!(opened.route().thread(), Some("new"), "it is still to come");
        opened.hear_outcome("chat");
        opened.remove("chat");
        assert_eq!(opened.route().thread(), None);
    }
}

use gpui::{Context, Window};
use sidebar::{Command, Host, HostId, ProjectId};
use stage::Page;

use crate::phone::route::Route;
use crate::phone::route::row_kind::RowKind;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::threads::{level_of, rows};

const NO_THREAD: &str = "That thread is no longer on this computer.";
const NO_PAGE: &str = "The extension that brings this page is off.";

impl PhoneView {
    pub(crate) fn pick_host(
        &mut self,
        host: &HostId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.ports.ask(Command::SelectHost(host.clone()));
        self.follow(window, cx);
        let page = self.route.page();
        self.stage
            .update(cx, |stage, cx| stage.open(page, window, cx));
    }

    pub(crate) fn go_where_the_host_was_left(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self.ports.places.shown_host();
        let Some(host) = shown.filter(|host| self.route.host() != Some(host.as_str())) else {
            return;
        };
        self.go(|route| route.enter_host(host.as_str()));
        if let Some(path) = rows(&self.route) {
            self.threads
                .update(cx, |threads, cx| threads.open_path(path, cx));
        }
        let level = level_of(&self.route, self.threads.read(cx));
        let page = self.route.page();
        self.stage.update(cx, |stage, cx| {
            stage.open_level(level, window, cx);
            stage.open(page, window, cx);
        });
    }

    pub(crate) fn keep_the_place(
        &mut self,
        cx: &Context<'_, Self>,
    ) {
        let stage = *self.stage.read(cx).stage();
        let path = self.threads.read(cx).path();
        if let Some((space, rows)) = path {
            let rows = rows.iter().map(|row| row.as_str().to_owned());
            let (space, rows) = (space.as_str().to_owned(), rows.collect());
            self.go(|route| route.walk((&space, rows)));
        }
        self.go(|route| route.stand_at(stage.opened(), stage.level()));
    }

    pub(crate) fn open_thread(
        &mut self,
        thread: (&str, &str),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.open_row((thread, RowKind::Thread), window, cx);
    }

    pub(crate) fn open_an_asked_thread(
        &mut self,
        thread: &str,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let places = &self.ports.places;
        let mut spaces = places.projects().into_iter().map(|space| space.id);
        let lists = |space: &ProjectId| {
            let rows = places.tree(space).rows;
            let mut chats = rows.iter().filter(|row| row.kind == sidebar::RowKind::Chat);
            chats.any(|row| row.id.as_str() == thread)
        };
        let Some(space) = spaces.find(lists) else {
            return self.show_note(NO_THREAD.to_owned(), cx);
        };
        self.open_thread((space.as_str(), thread), window, cx);
    }

    pub(crate) fn open_page(
        &mut self,
        row: (&str, &str),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.page_of_the_folder(row.1, cx) == pagefeed::Route::Refuse {
            return self.show_note(NO_PAGE.to_owned(), cx);
        }
        self.open_row((row, RowKind::Folder), window, cx);
    }

    fn open_row(
        &mut self,
        row: ((&str, &str), RowKind),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (thread, kind) = row;
        self.lead_the_desk_to(thread.0);
        self.go_where_the_host_was_left(window, cx);
        self.awaited = Some(thread.1.to_owned());
        self.go(|route| route.open_row(thread, kind));
        self.stage
            .update(cx, |stage, cx| stage.open(Page::Thread, window, cx));
        self.leave_a_gone_thread(window, cx);
        self.show_the_thread(cx);
    }

    pub(crate) fn leave_the_thread(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.go(Route::leave_thread);
        self.stage
            .update(cx, |stage, cx| stage.open(Page::Threads, window, cx));
    }

    pub(crate) fn lead_the_desk_to(
        &self,
        space: &str,
    ) {
        let space = ProjectId::from(space);
        let places = &self.ports.places;
        let shown = places.shown_host();
        let is_shown = |host: &Host| shown.as_ref() == Some(&host.id);
        let hosts = places.hosts();
        let mut owners = hosts.iter().filter(|host| self.has_space(&host.id, &space));
        let owner = owners.clone().find(|host| is_shown(host)).or(owners.next());
        if let Some(host) = owner.filter(|host| !is_shown(host)) {
            self.ports.ask(Command::SelectHost(host.id.clone()));
        }
        if places.active_project().as_ref() != Some(&space) {
            self.ports.ask(Command::SelectProject(space));
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;
    use store::Outcome;

    use super::*;
    use crate::phone::shown::test_support::opened::{open, open_with};

    #[gpui::test]
    fn each_host_opens_where_it_was_left(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("devbox");
        route.open_thread(("site", "t9"));
        route.enter_host("local");
        let mut opened = open(cx, (route, px(402.0)));
        opened.press_part("row inv demo");
        opened.show_host("devbox");
        assert_eq!(opened.standing(), (Page::Thread, 0));
        assert_eq!(opened.route().host(), Some("devbox"));
        assert_eq!(opened.left_of("page-thread"), px(0.0), "the strip is shut");
        opened.press("back-thread");
        opened.open_the_hosts();
        opened.press_part("host-local");
        assert!(opened.asked(&Command::SelectHost(HostId::from("local"))));
        assert_eq!(opened.standing(), (Page::Threads, 1));
        assert_eq!(
            opened.route().path(),
            Some(("inv", &["demo".to_owned()][..]))
        );
        assert_eq!(opened.part_label("title"), "demo");
    }

    #[gpui::test]
    fn a_level_comes_back_only_with_its_path(cx: &mut TestAppContext) {
        type Left = (&'static str, &'static [&'static str], u16);
        const CASES: [Left; 4] = [
            ("inv", &["demo"], 1),
            ("website", &["demo"], 0),
            ("inv", &[], 0),
            ("inv", &["gone"], 0),
        ];
        for (space, folders, level) in CASES {
            let mut route = Route::default();
            route.enter_host("devbox");
            let folders: Vec<String> = folders.iter().map(|&one| one.to_owned()).collect();
            route.walk((space, folders));
            route.stand_at(Page::Threads, 1);
            route.enter_host("local");
            let mut opened = open_with(cx, (route, px(402.0)), DemoShell::on_down_host());
            opened.show_host("local");
            opened.show_host("devbox");
            assert_eq!(opened.standing(), (Page::Threads, level), "{space}");
        }
    }

    #[gpui::test]
    fn the_way_back_is_kept(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
        opened.press("back-thread");
        assert_eq!(opened.route().page(), Page::Threads);
        assert!(opened.route().thread().is_some(), "a swipe opens it again");
    }

    #[gpui::test]
    fn a_page_opens_another_thread_and_says_when_it_is_gone(cx: &mut TestAppContext) {
        let cases = [
            ("working", Some("working"), vec![]),
            ("folder", Some("chat"), vec![NO_THREAD.to_owned()]),
            ("gone", Some("chat"), vec![NO_THREAD.to_owned()]),
        ];
        for (asked, shown, notes) in cases {
            let mut route = Route::default();
            route.enter_host("local");
            route.open_thread(("inv", "chat"));
            let mut opened = open(cx, (route, px(402.0)));
            opened.page_says(&format!(
                r#"{{"sdk":1,"kind":"pane.open","typeId":"core.chat","params":{{"threadId":"{asked}"}}}}"#
            ));
            assert_eq!(opened.route().thread_id(), shown, "{asked}");
            assert_eq!(opened.standing().0, Page::Thread, "{asked}");
            assert_eq!(opened.notes(), notes, "{asked}");
        }
    }

    fn made() -> Outcome {
        Outcome::OpenChat {
            chat: "new".into(),
            project: "website".into(),
        }
    }

    #[gpui::test]
    fn a_new_thread_opens_in_the_space_and_on_the_host_it_was_made_for(cx: &mut TestAppContext) {
        type Shell = fn() -> DemoShell;
        const CASES: [(&str, Shell, &str); 2] = [
            ("local", DemoShell::rich, "local"),
            ("local", DemoShell::on_down_host, "devbox"),
        ];
        for (shown, shell, owner) in CASES {
            let mut opened = open_with(cx, (Route::default(), px(402.0)), shell());
            opened.show_host(shown);
            opened.send(made());
            let route = opened.route();
            assert_eq!(
                (route.host(), route.thread_id()),
                (Some(owner), Some("new"))
            );
            assert!(opened.asked(&Command::SelectProject("website".into())));
            assert_eq!(opened.standing().0, Page::Thread);
        }
    }
}

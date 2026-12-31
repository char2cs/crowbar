use gpui::{Context, Window};
use sidebar::{Command, HostId, ProjectId, RowId};
use stage::{Gesture, Page};
use stageview::StageEvent;

use crate::phone::route::Route;
use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(super) fn hear_stage(
        &mut self,
        event: &StageEvent,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            StageEvent::Moved => {
                let stage = *self.stage.read(cx).stage();
                self.go(|route| route.stand_at(stage.opened(), stage.level()));
            },
            StageEvent::Host(host) => {
                self.enter_host(host, window, cx);
                self.follow(window, cx);
            },
            StageEvent::Title(_) | StageEvent::Button(..) | StageEvent::Rail(_) => {
                tracing::debug!(?event, "the page that answers this is not open");
            },
        }
    }

    pub(super) fn leads_somewhere(
        &self,
        gesture: Gesture,
    ) -> bool {
        match gesture {
            Gesture::Back(_) | Gesture::Strip | Gesture::Deeper(stage::Layer::Path) => true,
            Gesture::Deeper(stage::Layer::Pages) => self.route.thread().is_some(),
            Gesture::NextSpace | Gesture::Search => false,
        }
    }

    pub(super) fn enter_host(
        &mut self,
        host: &HostId,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.go(|route| route.enter_host(host.as_str()));
        self.open_the_list(window, cx);
    }

    pub(super) fn open_the_list(
        &mut self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.stage
            .update(cx, |stage, cx| stage.open_level(0, window, cx));
        let is_there = self.stage.read(cx).stage().opened() == Page::Threads;
        if is_there {
            return;
        }
        self.stage
            .update(cx, |stage, cx| stage.open(Page::Threads, window, cx));
    }

    pub(super) fn open_thread(
        &mut self,
        thread: &str,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.go(|route| route.open_thread(thread));
        self.stage
            .update(cx, |stage, cx| stage.open(Page::Thread, window, cx));
    }

    pub(super) fn start_thread(&self) {
        let folder = self.route.folder().map(RowId::from);
        let space = self.route.space().map(ProjectId::from);
        let command = folder.map(Command::Thread);
        let command = command.or_else(|| space.map(Command::NewThread));
        if let Some(command) = command {
            self.ports.ask(command);
        }
    }

    pub(super) fn close_tab(&mut self) {
        self.go(Route::close_tab);
    }

    pub(super) fn go(
        &mut self,
        change: impl FnOnce(&mut Route),
    ) {
        let before = self.route.clone();
        change(&mut self.route);
        if before == self.route {
            return;
        }
        self.route.save(&*self.ports.keeper);
        self.say_shortcuts();
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;

    use super::*;
    use crate::phone::shown::test_support::opened::{open, open_with};

    #[gpui::test]
    fn another_host_begins_at_its_list(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.enter_space("inv");
        route.open_thread("chat");
        route.stand_at(Page::Threads, 0);
        let mut opened = open_with(cx, (route, px(402.0)), DemoShell::rich());
        opened.open_the_hosts();
        opened.press("rail-host-devbox");
        let route = opened.route();
        assert_eq!((route.host(), route.thread()), (Some("devbox"), None));
        assert!(opened.asked(&Command::SelectHost(HostId::from("devbox"))));
        assert_eq!(opened.standing(), (Page::Threads, 0));
    }

    #[gpui::test]
    fn a_new_thread_starts_where_the_list_stands(cx: &mut TestAppContext) {
        let mut in_a_folder = Route::default();
        in_a_folder.enter_host("local");
        in_a_folder.enter_space("inv");
        in_a_folder.enter_folder("folder");
        for (route, want) in [
            (Route::default(), Command::NewThread(ProjectId::from("inv"))),
            (in_a_folder, Command::Thread(RowId::from("folder"))),
        ] {
            let mut opened = open(cx, (route, px(402.0)));
            opened.tell(r#"{"kind":"newThread"}"#);
            assert!(opened.asked(&want), "{want:?}");
        }
    }

    #[gpui::test]
    fn the_way_back_is_kept(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.enter_space("inv");
        route.open_thread("chat");
        let mut opened = open(cx, (route, px(402.0)));
        opened.press("back-thread");
        assert_eq!(opened.route().page(), Page::Threads);
    }
}

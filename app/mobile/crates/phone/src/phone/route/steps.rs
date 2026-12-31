use stage::Page;

use crate::phone::route::Route;
use crate::phone::route::place::Place;

impl Route {
    pub fn enter_host(
        &mut self,
        host: &str,
    ) {
        if self.host() == Some(host) {
            return;
        }
        *self = Self {
            host: Some(host.to_owned()),
            ..Self::default()
        };
    }

    pub fn enter_space(
        &mut self,
        space: &str,
    ) {
        if self.space() == Some(space) {
            return;
        }
        *self = Self {
            host: self.host.take(),
            space: Some(space.to_owned()),
            ..Self::default()
        };
    }

    pub fn leave_what_is_gone(
        &mut self,
        is_there: impl Fn(&str) -> bool,
    ) {
        let held = self.folders.iter().take_while(|folder| is_there(folder));
        let held = held.count();
        self.folders.truncate(held);
        self.level = self.level.min(u16::try_from(held).unwrap_or(u16::MAX));
        if self.thread().is_none_or(is_there) {
            return;
        }
        self.thread = None;
        self.tab = None;
        self.place = Place::Threads;
    }

    pub fn enter_folder(
        &mut self,
        folder: &str,
    ) {
        self.folders.truncate(self.level.into());
        self.folders.push(folder.to_owned());
        self.level = self.level.saturating_add(1);
        self.place = Place::Threads;
    }

    pub fn open_thread(
        &mut self,
        thread: &str,
    ) {
        if self.thread() != Some(thread) {
            self.tab = None;
        }
        self.thread = Some(thread.to_owned());
        self.place = Place::Thread;
    }

    pub fn open_tab(
        &mut self,
        tab: &str,
    ) {
        self.tab = Some(tab.to_owned());
        self.place = Place::Code;
    }

    pub fn close_tab(&mut self) {
        self.tab = None;
    }

    pub fn stand_at(
        &mut self,
        page: Page,
        level: u16,
    ) {
        self.place = page.into();
        self.level = level;
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn deep() -> Route {
        let mut route = Route::default();
        route.enter_host("studio");
        route.enter_space("crowbar");
        route.enter_folder("mobile");
        route.enter_folder("ios");
        route.open_thread("t1");
        route.open_tab("main.rs");
        route
    }

    fn told(route: &Route) -> String {
        let parts = [route.space(), route.thread(), route.tab()];
        let [space, thread, tab] = parts.map(|part| part.unwrap_or("-"));
        format!(
            "{:?} {space} {} {thread} {tab}",
            route.page(),
            route.level()
        )
    }

    #[test]
    fn each_step_keeps_what_lies_above_it_and_forgets_what_lies_below() {
        type Step = fn(&mut Route);
        const CASES: [(Step, &str); 8] = [
            (
                |route| route.enter_host("studio"),
                "Code crowbar 2 t1 main.rs",
            ),
            (|route| route.enter_host("laptop"), "Threads - 0 - -"),
            (
                |route| route.enter_space("crowbar"),
                "Code crowbar 2 t1 main.rs",
            ),
            (|route| route.enter_space("site"), "Threads site 0 - -"),
            (
                |route| route.open_thread("t1"),
                "Thread crowbar 2 t1 main.rs",
            ),
            (|route| route.open_thread("t2"), "Thread crowbar 2 t2 -"),
            (Route::close_tab, "Code crowbar 2 t1 -"),
            (
                |route| route.stand_at(Page::Threads, 1),
                "Threads crowbar 1 t1 main.rs",
            ),
        ];
        for (at, (step, want)) in CASES.into_iter().enumerate() {
            let mut route = deep();
            step(&mut route);
            assert_eq!(told(&route), want, "step {at}");
        }
    }

    #[test]
    fn a_folder_that_was_left_waits_until_another_is_entered() {
        let mut route = deep();
        for (level, folder) in [(1, Some("mobile")), (0, None), (2, Some("ios"))] {
            route.stand_at(Page::Threads, level);
            assert_eq!(route.folder(), folder, "{level}");
        }
        route.stand_at(Page::Threads, 1);
        route.enter_folder("docs");
        assert_eq!((route.level(), route.folder()), (2, Some("docs")));
    }
}

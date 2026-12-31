use stage::Page;

use crate::phone::route::Route;
use crate::phone::route::place::Place;
use crate::phone::route::thread::Thread;

impl Route {
    pub fn enter_host(
        &mut self,
        host: &str,
    ) {
        if self.host() == Some(host) {
            return;
        }
        let kept = self.elsewhere.remove(host).unwrap_or_default();
        let left = std::mem::replace(&mut self.stop, kept);
        if let Some(before) = self.host.replace(host.to_owned()) {
            self.elsewhere.insert(before, left);
        }
    }

    pub fn forget_all_but(
        &mut self,
        hosts: &[&str],
    ) {
        self.elsewhere
            .retain(|host, _| hosts.contains(&host.as_str()));
    }

    pub fn walk(
        &mut self,
        (space, path): (&str, Vec<String>),
    ) {
        self.stop.space = Some(space.to_owned());
        self.stop.path = path;
    }

    pub fn open_thread(
        &mut self,
        (space, id): (&str, &str),
    ) {
        let thread = Thread {
            space: space.to_owned(),
            id: id.to_owned(),
        };
        if self.thread() != Some(&thread) {
            self.stop.tab = None;
        }
        self.stop.thread = Some(thread);
        self.stop.place = Place::Thread;
    }

    pub fn leave_thread(&mut self) {
        self.stop.thread = None;
        self.stop.tab = None;
        self.stop.place = Place::Threads;
    }

    pub fn open_tab(
        &mut self,
        tab: &str,
    ) {
        self.stop.tab = Some(tab.to_owned());
        self.stop.place = Place::Code;
    }

    pub fn close_tab(&mut self) {
        self.stop.tab = None;
    }

    pub fn stand_at(
        &mut self,
        page: Page,
        level: u16,
    ) {
        self.stop.place = page.into();
        self.stop.level = level;
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn deep() -> Route {
        let mut route = Route::default();
        route.enter_host("studio");
        route.walk(("crowbar", vec!["mobile".into(), "ios".into()]));
        route.open_thread(("crowbar", "t1"));
        route.open_tab("main.rs");
        route.stand_at(Page::Code, 2);
        route
    }

    fn told(route: &Route) -> String {
        let thread = route.thread().map(|thread| thread.id.as_str());
        let [thread, tab] = [thread, route.tab()].map(|part| part.unwrap_or("-"));
        let path = route.path().map(|(_, path)| path.join("/"));
        let path = path.unwrap_or_default();
        format!("{:?} {path} {} {thread} {tab}", route.page(), route.level())
    }

    #[test]
    fn each_step_keeps_what_lies_above_it_and_forgets_what_lies_below() {
        type Step = fn(&mut Route);
        const CASES: [(Step, &str); 8] = [
            (
                |route| route.enter_host("studio"),
                "Code mobile/ios 2 t1 main.rs",
            ),
            (|route| route.enter_host("laptop"), "Threads  0 - -"),
            (
                |route| route.walk(("crowbar", vec!["docs".into()])),
                "Code docs 2 t1 main.rs",
            ),
            (
                |route| route.open_thread(("crowbar", "t1")),
                "Thread mobile/ios 2 t1 main.rs",
            ),
            (
                |route| route.open_thread(("crowbar", "t2")),
                "Thread mobile/ios 2 t2 -",
            ),
            (Route::leave_thread, "Threads mobile/ios 2 - -"),
            (Route::close_tab, "Code mobile/ios 2 t1 -"),
            (
                |route| route.stand_at(Page::Threads, 1),
                "Threads mobile/ios 1 t1 main.rs",
            ),
        ];
        for (at, (step, want)) in CASES.into_iter().enumerate() {
            let mut route = deep();
            step(&mut route);
            assert_eq!(told(&route), want, "step {at}");
        }
    }

    #[test]
    fn every_host_keeps_the_place_it_was_left_at() {
        let mut route = deep();
        let left = told(&route);
        route.enter_host("laptop");
        route.open_thread(("site", "t9"));
        route.enter_host("studio");
        assert_eq!(told(&route), left);
        route.enter_host("laptop");
        assert_eq!(told(&route), "Thread  0 t9 -");
    }

    #[test]
    fn a_host_that_is_unpaired_is_forgotten() {
        let mut route = deep();
        route.enter_host("laptop");
        route.forget_all_but(&["laptop"]);
        route.enter_host("studio");
        assert_eq!(told(&route), "Threads  0 - -");
    }
}

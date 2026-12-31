use gpui::{App, Window};
use sheet::Request;
use stage::Page;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::said::capsule::capsule;

impl PhoneView {
    pub(crate) fn say_capsule(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        let capsule = self.capsule_over_the_list(window, cx);
        if self.over.capsule == capsule {
            return;
        }
        let said = capsule.as_ref().unwrap_or(&Request::HideCapsule);
        self.ports.voice.say(said);
        self.over.capsule = capsule;
    }

    fn capsule_over_the_list(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<Request> {
        let outage = self.outage.as_ref()?;
        let link = outage.link()?;
        let is_searched = self.threads.read(cx).is_searched();
        let column = self.stage.read(cx).column(Page::Threads, window, cx);
        let column = column.filter(|_| !is_searched)?;
        Some(capsule((link, outage.name()), column))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open_with};

    fn on_a_lost_computer(
        cx: &mut TestAppContext,
        (route, width): (Route, f32),
    ) -> Opened {
        let demo = DemoShell::on_down_host();
        let mut opened = open_with(cx, (route, px(width)), demo);
        opened.wait(Duration::from_millis(500));
        opened
    }

    fn left_and_seen(opened: &Opened) -> Option<(f32, f32)> {
        let capsule = opened.capsule()?;
        Some((capsule.frame.x, capsule.clip.x + capsule.clip.width))
    }

    #[gpui::test]
    fn the_capsule_goes_along_with_the_list(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (Route::default(), 402.0));
        assert_eq!(left_and_seen(&opened), Some((21.0, 402.0)));
        opened.open_the_hosts();
        assert_eq!(left_and_seen(&opened), Some((109.0, 402.0)));
        opened.press("shut-strip");
        assert_eq!(left_and_seen(&opened), Some((21.0, 402.0)));
    }

    fn in_a_thread() -> Route {
        let mut route = Route::default();
        route.enter_host("devbox");
        route.open_thread(("inv", "chat"));
        route
    }

    #[gpui::test]
    fn the_capsule_is_uncovered_by_the_thread_that_slides_away(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (in_a_thread(), 402.0));
        assert_eq!(left_and_seen(&opened), None);
        assert_eq!(opened.announced().len(), 1, "but it is heard");
        opened.tell(r#"{"kind":"pressHeaderButton","id":"back-thread"}"#);
        opened.wait(Duration::from_millis(120));
        let (_, seen) = left_and_seen(&opened).expect("a part of the list is seen");
        assert!(seen > 0.0 && seen < 402.0, "{seen}");
        opened.settle();
        assert_eq!(left_and_seen(&opened), Some((21.0, 402.0)));
        assert_eq!(opened.announced().len(), 1);
    }

    #[gpui::test]
    fn on_the_ipad_the_capsule_stands_over_the_column_of_the_list(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (in_a_thread(), 1210.0));
        let list = opened.window.debug_bounds("page-threads").unwrap();
        let frame = opened.capsule().unwrap().frame;
        let middle = frame.x + frame.width / 2.0;
        assert_eq!(px(middle), list.center().x);
        assert!(px(frame.x + frame.width) < list.right());
    }

    #[gpui::test]
    fn the_capsule_makes_way_for_the_search(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (Route::default(), 402.0));
        opened.tell(r#"{"kind":"shortcut","id":"search"}"#);
        opened.settle();
        assert_eq!(opened.capsule(), None);
        opened.press_part("search-end");
        opened.settle();
        assert!(opened.capsule().is_some());
        assert_eq!(opened.announced().len(), 1, "it is said once");
    }
}

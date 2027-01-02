use gpui::{App, Window};
use sheet::Request;
use stage::Page;
use stageview::Column;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::said::capsule::capsule;

impl PhoneView {
    pub(crate) fn say_capsule(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        let capsule = self.capsule_over_a_page(window, cx);
        if self.over.capsule == capsule {
            return;
        }
        let said = capsule.as_ref().unwrap_or(&Request::HideCapsule);
        self.ports.voice.say(said);
        self.over.capsule = capsule;
    }

    fn capsule_over_a_page(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<Request> {
        let outage = self.outage.as_ref()?;
        let link = outage.link()?;
        let column = self.column_of_the_capsule(window, cx)?;
        Some(capsule((link, outage.name()), column))
    }

    fn column_of_the_capsule(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<Column> {
        let stage = self.stage.read(cx);
        let Some(list) = stage.column(Page::Threads, window, cx) else {
            return self.beside_no_list(window, cx);
        };
        let list = list.up_to(window.viewport_size().width.into());
        let field = self.threads.read(cx).search_ends_at(window);
        Some(field.map_or(list, |end| list.under(end)))
    }

    fn beside_no_list(
        &self,
        window: &Window,
        cx: &App,
    ) -> Option<Column> {
        let stage = self.stage.read(cx);
        let code = stage.column(Page::Code, window, cx);
        let files = stage.column(Page::Files, window, cx).map(|files| {
            let filter = self.work.beside.files.read(cx).filter_ends_at();
            filter.map_or(files, |end| files.under(end))
        });
        let width = |column: &Column| column.seen.width;
        let both = [code, files].into_iter().flatten();
        both.max_by(|one, other| width(one).total_cmp(&width(other)))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open_with};

    const SIZES: [&str; 2] = [
        r#"{"kind":"surroundings","safeArea":{"top":0,"left":0,"bottom":0,"right":0},"dark":false,"textScale":1,"traits":[]}"#,
        r#"{"kind":"surroundings","safeArea":{"top":0,"left":0,"bottom":0,"right":0},"dark":false,"textScale":3,"traits":[]}"#,
    ];

    fn on_a_lost_computer(
        cx: &mut TestAppContext,
        (route, width): (Route, f32),
    ) -> Opened {
        let demo = DemoShell::on_down_host();
        let mut opened = open_with(cx, (route, px(width)), demo);
        opened.wait(Duration::from_secs(1));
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
        assert_eq!(left_and_seen(&opened), Some((100.0, 402.0)));
        let frame = opened.capsule().expect("it is seen").frame;
        assert_eq!(frame.x + frame.width, 390.0, "as far from the other edge");
        opened.press("shut-strip");
        assert_eq!(left_and_seen(&opened), Some((21.0, 402.0)));
    }

    #[gpui::test]
    fn the_capsule_stands_under_the_header_of_every_size(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (Route::default(), 402.0));
        for (size, header) in SIZES.into_iter().zip([56.0, 168.0]) {
            opened.tell(size);
            opened.settle();
            let space = opened.window.debug_bounds("page-threads").unwrap();
            let top = px(opened.capsule().expect("it is seen").frame.y) - space.top();
            assert!(top >= px(header) && top < px(header + 10.0), "{top}");
        }
    }

    #[gpui::test]
    fn the_capsule_stays_while_a_link_asks(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (Route::default(), 402.0));
        let before = opened.capsule();
        opened.open_link("crowbar://pair?a=127.0.0.1:1&c=482913&f=abababababababababababababababababababababababababababababababab&n=Mac");
        opened.settle();
        assert!(before.is_some() && opened.alert().is_some());
        assert_eq!(opened.capsule(), before);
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
    fn the_capsule_stands_under_the_search_field_of_every_size(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (Route::default(), 402.0));
        opened.tell(r#"{"kind":"shortcut","id":"search"}"#);
        for size in SIZES {
            opened.tell(size);
            opened.settle();
            let field = opened.part("search-end").bottom();
            let top = px(opened.capsule().expect("it is seen").frame.y);
            assert!(top >= field && top < field + px(40.0), "{size}: {top}");
        }
        opened.press_part("search-end");
        opened.settle();
        assert!(opened.capsule().is_some());
        assert_eq!(opened.announced().len(), 1, "it is said once");
    }
    fn over(
        opened: &mut Opened,
        page: &'static str,
    ) -> bool {
        let column = opened.window.debug_bounds(page).expect("it is drawn");
        let frame = opened.capsule().expect("a capsule").frame;
        px(frame.x) >= column.left() && px(frame.x + frame.width) <= column.right()
    }

    #[gpui::test]
    fn on_the_code_page_the_same_capsule_goes_along_with_it(cx: &mut TestAppContext) {
        let mut opened = on_a_lost_computer(cx, (in_a_thread(), 402.0));
        opened.tell(r#"{"kind":"pressHeaderButton","id":"open-code-thread"}"#);
        opened.wait(Duration::from_millis(60));
        let (sliding, _) = left_and_seen(&opened).expect("it comes with its page");
        assert!(sliding > 21.0, "{sliding}");
        opened.settle();
        assert_eq!(left_and_seen(&opened), Some((21.0, 402.0)));
        opened.press("open-files-code");
        opened.settle();
        let filter = opened.part("filter");
        let capsule = opened.capsule().expect("it stands over the files");
        assert!(over(&mut opened, "page-files"), "{capsule:?}");
        assert!(px(capsule.frame.y) >= filter.bottom(), "the filter is free");
        assert_eq!(px(capsule.clip.x), filter.left(), "nothing is cut off");
        opened.press("open-files-code");
        opened.settle();
        assert_eq!(left_and_seen(&opened), Some((21.0, 402.0)));
        assert_eq!(opened.announced().len(), 1, "it is said once");
    }

    #[gpui::test]
    fn beside_the_list_the_code_page_has_none_of_its_own(cx: &mut TestAppContext) {
        for (width, page) in [(1210.0, "page-threads"), (834.0, "page-code")] {
            let mut opened = on_a_lost_computer(cx, (in_a_thread(), width));
            opened.press("open-code-thread");
            opened.settle();
            assert!(over(&mut opened, page), "{width}");
        }
    }
}

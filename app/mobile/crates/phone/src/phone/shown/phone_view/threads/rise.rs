use gpui::{Context, Window};
use stage::Page;
use stageview::Rise;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::threads::glide::stop;

impl PhoneView {
    pub(crate) fn scroll_to_the_top(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        window.defer(cx, stop);
        let page = self.stage.read(cx).stage().opened();
        match page {
            Page::Threads => self.raise_the_threads(window, cx),
            Page::Files => self
                .work
                .beside
                .files
                .update(cx, |files, cx| files.scroll_to_top(window, cx)),
            Page::Thread | Page::Code => self
                .work
                .desk
                .update(cx, |desk, cx| desk.scroll_to_top(page, cx)),
        }
    }

    fn raise_the_threads(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(list) = self.threads.read(cx).list_in_front() else {
            return;
        };
        self.threads
            .update(cx, |_, cx| Rise::begin(list, window, cx));
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const TAPPED: &str = r#"{"kind":"scrollToTop"}"#;
    const SHORT: (f32, f32) = (402.0, 180.0);

    fn asks_a_page(opened: &Opened) -> bool {
        opened.web.heard("scrollTo({ top: 0")
    }

    fn offset(opened: &Opened) -> f32 {
        opened.ear.view.read_with(&opened.window, |view, cx| {
            let list = view.threads.read(cx).list_in_front();
            list.expect("a list").offset().y.into()
        })
    }

    fn scrolled(cx: &mut TestAppContext) -> Opened {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.stand_on(SHORT, (0.0, 0.0));
        opened.fling("row inv demo", (0.0, -40.0));
        opened.settle();
        assert!(offset(&opened) < -20.0);
        opened
    }

    #[gpui::test]
    fn the_status_bar_leads_the_list_to_its_top(cx: &mut TestAppContext) {
        let mut opened = scrolled(cx);
        opened.tell(TAPPED);
        opened.settle();
        opened.frame();
        assert!(offset(&opened).abs() < f32::EPSILON);
    }

    #[gpui::test]
    fn a_list_that_still_glides_is_led_to_its_top(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.stand_on(SHORT, (0.0, 0.0));
        opened.fling("row inv demo", (0.0, -40.0));
        let left = offset(&opened);
        opened.wait(Duration::from_millis(16));
        opened.frame();
        assert!(offset(&opened) < left, "it glides");
        opened.tell(TAPPED);
        opened.settle();
        opened.frame();
        assert!(offset(&opened).abs() < f32::EPSILON);
    }

    #[gpui::test]
    fn the_way_to_the_top_ends_where_a_finger_scrolls(cx: &mut TestAppContext) {
        let mut opened = scrolled(cx);
        let low = offset(&opened);
        opened.tell(TAPPED);
        opened.wait(Duration::from_millis(60));
        opened.frame();
        let between = offset(&opened);
        assert!(low < between && between < 0.0, "{low} {between}");
        opened.fling("row inv demo", (0.0, -15.0));
        opened.settle();
        opened.frame();
        assert!(offset(&opened) < -1.0);
    }

    #[gpui::test]
    fn the_status_bar_reaches_the_chat_only_while_it_is_in_front(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
        opened.press("open-code-thread");
        opened.tell(TAPPED);
        opened.press("back-code");
        assert!(!asks_a_page(&opened), "the code was in front");
        opened.tell(TAPPED);
        assert!(asks_a_page(&opened));
    }
}

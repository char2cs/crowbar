pub(crate) mod filling;
mod row;
pub(crate) mod standing;

use codeview::Thread;
use gpui::Context;
use stage::Page;
use stageview::Words;
use store::extensions::ThreadSlots;

use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn show_the_thread(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.keep_the_names();
        let slots = self.slots();
        let Some(thread) = self.thread_to_show(slots.as_ref(), cx) else {
            self.follow_places(cx);
            self.show_the_code(None, cx);
            return self.say_why_there_is_no_page(slots.as_ref(), cx);
        };
        let words = self.words_of(&thread, slots.as_ref());
        self.stand_on_the_page((&thread.id, words), None, cx);
        self.show_the_code(Some(&thread), cx);
        let is_behind = self.route.page() == Page::Threads && !self.has_rested();
        if !is_behind {
            self.bring_to_the_desk(thread, cx);
        }
        self.follow_places(cx);
    }

    fn bring_to_the_desk(
        &self,
        thread: Thread,
        cx: &mut Context<'_, Self>,
    ) {
        let desk = &self.work.desk;
        if desk.read(cx).thread() != Some(&thread) {
            desk.update(cx, |desk, cx| desk.show_thread(thread, cx));
        }
        desk.update(cx, codeview::Workspace::close_withdrawn);
    }

    fn say_why_there_is_no_page(
        &mut self,
        slots: Option<&ThreadSlots>,
        cx: &mut Context<'_, Self>,
    ) {
        let row = self.route.thread();
        let off = row.and_then(|row| Some((self.on_the_desk(row, slots), self.what_is_off(row)?)));
        let Some((row, off)) = off else {
            return self.empty_the_page(cx);
        };
        let words = Words {
            opens: None,
            ..self.words_of(&row, slots)
        };
        self.stand_on_the_page((&row.id, words), Some(&off), cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{begin, open};
    use sidebar::DemoShell;

    fn behind_the_list() -> Route {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        route.stand_at(Page::Threads, 0);
        assert_eq!(
            (route.page(), route.thread_id()),
            (Page::Threads, Some("chat"))
        );
        route
    }

    #[gpui::test]
    fn the_first_picture_of_the_list_waits_for_no_web_page(cx: &mut TestAppContext) {
        for (route, pages) in [(Route::default(), 1), (behind_the_list(), 2)] {
            let mut opened = begin(cx, (route, px(402.0)), DemoShell::rich());
            assert!(
                opened.find_part("row inv demo").is_some(),
                "the list stands"
            );
            assert_eq!(opened.web.live(), 0, "nothing else was made for it");
            opened.frame();
            assert_eq!(opened.web.live(), pages, "what comes next is made after it");
        }
    }

    #[gpui::test]
    fn no_web_page_is_made_while_the_list_is_still_read(cx: &mut TestAppContext) {
        let mut opened = begin(cx, (behind_the_list(), px(402.0)), DemoShell::loading());
        opened.frame();
        assert_eq!(opened.web.live(), 0);
        opened.hear_outcome("chat");
        assert!(
            opened.web.live() > 0,
            "a thread that is opened waits for nothing"
        );
    }

    #[gpui::test]
    fn a_thread_that_the_app_opens_with_gets_its_page_at_once(cx: &mut TestAppContext) {
        let mut route = behind_the_list();
        route.open_thread(("inv", "chat"));
        let mut opened = begin(cx, (route, px(402.0)), DemoShell::rich());
        assert_eq!(opened.web.live(), 1);
        opened.load();
        opened.frame();
        assert_eq!(opened.web.live(), 2, "the next one is ready behind it");
    }

    #[gpui::test]
    fn the_next_page_waits_off_the_screen_where_the_thread_s_page_stands(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.hear_outcome("chat");
        opened.settle();
        opened.load();
        opened.settle();
        let thread = opened.web.place();
        let waiting = opened.web.waiting().expect("a page is kept ready");
        let aside = webview::Bounds {
            x: thread.x + 402.0,
            ..thread
        };
        assert_eq!(waiting, aside);
    }

    #[gpui::test]
    fn the_thread_s_page_hears_that_the_app_knows_it_to_be_empty(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.desk.unused.set(Some("chat"));
        opened.hear_outcome("chat");
        opened.settle();
        opened.load();
        opened.settle();
        assert!(opened.web.heard(r#""empty":"true""#));
    }

    #[gpui::test]
    fn a_thread_takes_the_page_that_is_ready_and_the_next_one_waits(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        assert_eq!((opened.web.live(), opened.web.shown()), (1, None));
        opened.hear_outcome("chat");
        opened.settle();
        let first = opened.web.shown().expect("the thread's page");
        assert!(opened.web.heard("chat"), "{:?}", opened.web.told(first));
        assert_eq!(opened.web.live(), 2, "one page is ready for the next");
        opened.load();
        opened.hear_outcome("other");
        opened.settle();
        assert_ne!(opened.web.shown(), Some(first));
        for thread in ["third", "fourth", "fifth"] {
            opened.load();
            opened.hear_outcome(thread);
            opened.settle();
            assert!(opened.web.heard(thread));
            assert!(opened.web.live() <= 4, "{}", opened.web.live());
        }
    }
}

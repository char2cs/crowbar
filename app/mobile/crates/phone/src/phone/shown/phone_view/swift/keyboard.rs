use gpui::{Context, Pixels, Window, px};
use sheet::{Answer, KeyboardHolder};
use stage::Page;
use webview::KeyboardMotion;

use crate::phone::shown::phone_view::PhoneView;

impl PhoneView {
    pub(crate) fn give_the_keyboard_to_the_shown_page(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        window.blur(cx);
        let is_free = self.shown_arrival(cx).is_none();
        let page = is_free.then(|| self.stage.read(cx).stage().opened());
        self.work
            .desk
            .update(cx, |desk, cx| desk.give_keyboard_to(page, cx));
    }

    pub(super) fn search(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.stage
            .update(cx, |stage, cx| stage.open(Page::Threads, window, cx));
        cx.defer_in(window, |view, window, cx| {
            view.threads
                .update(cx, |threads, cx| threads.open_search(window, cx));
        });
    }

    pub(crate) fn keep_the_keyboard_with_a_field(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if window.focused(cx).is_some() {
            self.take_the_keyboard_from_the_pages(cx);
        }
    }

    pub(super) fn take_the_keyboard_from_the_pages(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        self.work
            .desk
            .update(cx, |desk, cx| desk.give_keyboard_to(None, cx));
    }

    pub(super) fn make_room(
        &self,
        told: &Answer,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Answer::Keyboard {
            height,
            duration,
            curve,
            holder,
        } = told
        else {
            return;
        };
        let motion = KeyboardMotion {
            seconds: f64::from(*duration),
            curve: *curve,
        };
        let room = room_for(*holder, px(*height));
        self.stage
            .update(cx, |stage, cx| stage.make_room((room, motion), window, cx));
        self.make_room_in_the_dialog((room, motion), window, cx);
    }
}

fn room_for(
    holder: KeyboardHolder,
    height: Pixels,
) -> Pixels {
    match holder {
        KeyboardHolder::Gpui | KeyboardHolder::Web => height,
        KeyboardHolder::Sheet | KeyboardHolder::Nobody => Pixels::ZERO,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use panehost::{FOLLOWS, PRESSED};
    use webview::Id;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::phone_view::dialog::test_support::asked;
    use crate::phone::shown::test_support::opened::{Opened, open};

    fn raised(holder: &str) -> String {
        format!(
            r#"{{"kind":"keyboard","height":300,"duration":0.25,"curve":7,"holder":"{holder}"}}"#
        )
    }

    fn down() -> String {
        raised("nobody").replace("300", "0")
    }

    fn searching(cx: &mut TestAppContext) -> Opened {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.press_part("row inv demo");
        opened.search("spike");
        opened
    }

    fn with_a_thread(
        cx: &mut TestAppContext,
        width: f32,
    ) -> Opened {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        open(cx, (route, px(width)))
    }

    fn is_typed_here(opened: &mut Opened) -> bool {
        opened
            .window
            .update(|window, cx| window.focused(cx).is_some())
    }

    #[gpui::test]
    fn what_is_typed_after_a_thread_opens_goes_to_the_thread(cx: &mut TestAppContext) {
        let mut opened = searching(cx);
        assert!(is_typed_here(&mut opened));
        opened.open_the_found_thread();
        assert_eq!(opened.standing().0, Page::Thread);
        assert!(!is_typed_here(&mut opened));
        assert_eq!(opened.web.keys().last(), Some(&"focus"));
    }

    #[gpui::test]
    fn a_key_leads_from_the_chat_to_the_search(cx: &mut TestAppContext) {
        let mut opened = with_a_thread(cx, 402.0);
        opened.tell(r#"{"kind":"shortcut","id":"search"}"#);
        opened.settle();
        assert_eq!(opened.standing().0, Page::Threads);
        assert!(is_typed_here(&mut opened));
        opened.window.simulate_input("spike");
        opened.settle();
        assert!(opened.find_part("found inv child").is_some());
    }

    #[gpui::test]
    fn a_page_that_is_typed_in_keeps_the_keyboard_while_news_come(cx: &mut TestAppContext) {
        let mut opened = searching(cx);
        opened.open_the_found_thread();
        opened.web.say(PRESSED);
        opened.settle();
        opened.change();
        assert_eq!(opened.web.keys().last(), Some(&"focus"));
    }

    #[gpui::test]
    fn a_field_takes_the_keyboard_from_a_page(cx: &mut TestAppContext) {
        let mut opened = with_a_thread(cx, 1024.0);
        opened.web.say(PRESSED);
        opened.settle();
        assert_eq!(opened.web.keys().last(), Some(&"focus"));
        opened.search("s");
        assert!(is_typed_here(&mut opened));
        assert_eq!(opened.web.keys().last(), Some(&"focus_parent"));
        opened.web.say(PRESSED);
        opened.settle();
        assert!(!is_typed_here(&mut opened));
    }

    #[gpui::test]
    fn the_chat_is_told_how_much_of_it_is_seen(cx: &mut TestAppContext) {
        let mut opened = with_a_thread(cx, 402.0);
        opened.web.say(FOLLOWS);
        opened.load();
        assert!(opened.web.heard(r#""keyboard":false"#));
        let before = opened.web.place().height;
        opened.tell(&raised("web"));
        assert!((before - opened.web.place().height - 300.0).abs() < f64::EPSILON);
        assert!(opened.web.heard(r#""keyboard":true"#));
    }

    #[gpui::test]
    fn a_dialog_makes_room_too(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        let before = opened.web.place().height;
        opened.tell(&raised("web"));
        let after = opened.web.place().height;
        assert!(after < before, "{after} of {before}");
        opened.settle();
        assert!((opened.web.place().height - after).abs() < f64::EPSILON);
    }

    const PUT_AWAY: &str = r#"{"kind":"keyboardPutAway"}"#;
    const ENDS: &str = "activeElement?.blur()";

    fn ends(
        opened: &Opened,
        page: Id,
    ) -> usize {
        let told = opened.web.told(page).into_iter();
        told.filter(|script| script.contains(ENDS)).count()
    }

    #[gpui::test]
    fn a_keyboard_that_is_put_away_stays_away_until_the_box_is_tapped_again(
        cx: &mut TestAppContext
    ) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.press_part("row inv demo");
        opened.press_part("row inv chat");
        opened.settle();
        let page = opened.web.shown().expect("the thread");
        for round in 1..=2 {
            opened.web.say(PRESSED);
            opened.settle();
            opened.tell(&raised("web"));
            assert_eq!(ends(&opened, page), round - 1, "it is written in");
            opened.tell(PUT_AWAY);
            assert_eq!(ends(&opened, page), round);
            assert_eq!(opened.web.keys().last(), Some(&"focus_parent"));
            opened.press("back-thread");
            opened.settle();
            opened.press_part("row inv chat");
            opened.settle();
            assert_eq!(opened.standing().0, Page::Thread);
            assert_eq!(opened.web.keys().last(), Some(&"focus"));
        }
        assert_eq!(ends(&opened, page), 2, "nothing was written since");
    }

    #[gpui::test]
    fn a_page_that_is_left_while_it_is_written_in_comes_back_at_rest(cx: &mut TestAppContext) {
        let mut opened = with_a_thread(cx, 402.0);
        let page = opened.web.shown().expect("the thread");
        opened.web.say(PRESSED);
        opened.settle();
        opened.tell(&raised("web"));
        opened.press("back-thread");
        opened.settle();
        assert_eq!(ends(&opened, page), 1);
    }

    #[gpui::test]
    fn a_page_under_a_sheet_is_still_written_in(cx: &mut TestAppContext) {
        let mut opened = with_a_thread(cx, 402.0);
        let page = opened.web.shown().expect("the thread");
        opened.web.say(PRESSED);
        opened.settle();
        for told in [raised("web"), raised("sheet"), down(), raised("web")] {
            opened.tell(&told);
        }
        opened.settle();
        assert_eq!(ends(&opened, page), 0);
    }

    #[test]
    fn only_a_page_of_ours_makes_room() {
        for (holder, room) in [
            (KeyboardHolder::Gpui, 300.0),
            (KeyboardHolder::Web, 300.0),
            (KeyboardHolder::Sheet, 0.0),
            (KeyboardHolder::Nobody, 0.0),
        ] {
            assert_eq!(room_for(holder, px(300.0)), px(room), "{holder:?}");
        }
    }
}

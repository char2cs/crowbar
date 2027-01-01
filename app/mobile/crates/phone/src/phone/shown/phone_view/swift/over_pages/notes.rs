use codeview::CodePage;
use gpui::{App, Context, Window};
use sheet::{Frame, Note, Request};
use stage::Page;
use ui::Theme;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::news::pump::NOTE;
use crate::phone::swift::said::notes::{area, note};

const MOST: usize = 3;

impl PhoneView {
    pub(crate) fn say_notes(
        &mut self,
        window: &Window,
        cx: &App,
    ) {
        let standing = self.toasts.read(cx).standing().take(MOST);
        let theme = Theme::of(window, cx);
        let notes = standing.map(|toast| {
            let page = self.page_about(toast.key.as_deref(), cx);
            note(toast, self.area_on(page, window, cx), &theme)
        });
        let notes: Vec<_> = notes.collect();
        if self.over.notes == notes {
            return;
        }
        for text in unheard(&notes, &self.over.notes) {
            self.ports.voice.say(&Request::Announce { text });
        }
        self.ports.voice.say(&Request::Notes {
            notes: notes.clone(),
        });
        self.over.notes = notes;
    }

    pub(crate) fn dismiss_note(
        &self,
        id: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let mut standing = self.toasts.read(cx).standing();
        let Some(toast) = standing.find(|toast| toast.id.to_string() == id) else {
            return;
        };
        drop(standing);
        self.toasts
            .update(cx, |toasts, cx| toasts.dismiss(toast.id, cx));
        if let Some(key) = &toast.key {
            self.work
                .desk
                .update(cx, |desk, _| desk.message_dismissed(key));
        }
    }

    fn page_about(
        &self,
        key: Option<&str>,
        cx: &App,
    ) -> Page {
        match key {
            None => Page::Threads,
            Some(NOTE) => self.stage.read(cx).stage().opened(),
            Some(key) => self.work.desk.read(cx).page_of_message(key),
        }
    }

    fn area_on(
        &self,
        page: Page,
        window: &Window,
        cx: &App,
    ) -> Frame {
        let (page, room) = self.stage.read(cx).message_room(page, window, cx);
        area(room, self.kept_below(page, window, cx))
    }

    fn kept_below(
        &self,
        page: Option<Page>,
        window: &Window,
        cx: &App,
    ) -> f32 {
        let keyboard: f32 = self.stage.read(cx).keyboard().into();
        let edge = keyboard.max((self.ports.safe_area)(window).bottom.into());
        match page {
            Some(Page::Threads) => edge.max(self.room_of_the_button(window)),
            Some(Page::Thread) => edge.max(keyboard + self.work.desk.read(cx).message_box_room()),
            Some(Page::Files) if !self.stage.read(cx).stage().shows_one_page() => edge,
            Some(Page::Code | Page::Files) => edge + f32::from(CodePage::room_of_the_tabs(window)),
            None => edge,
        }
    }

    fn room_of_the_button(
        &self,
        window: &Window,
    ) -> f32 {
        match &self.button {
            Some(Request::NewThread { frame, .. }) => {
                f32::from(window.viewport_size().height) - frame.y
            },
            _ => 0.0,
        }
    }
}

fn unheard(
    notes: &[Note],
    heard: &[Note],
) -> Vec<String> {
    let words = |note: &Note| (note.id.clone(), text_of(note));
    let heard: Vec<_> = heard.iter().map(words).collect();
    let news = notes.iter().rev().map(words);
    let news = news.filter(|words| !heard.contains(words));
    news.map(|(_, text)| text).collect()
}

fn text_of(note: &Note) -> String {
    let title = note.title.iter();
    let parts: Vec<_> = title.chain([&note.text]).map(String::as_str).collect();
    parts.join(", ")
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use ui::{ToastContent, ToastKind, ToastLifetime};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const KEYBOARD: &str =
        r#"{"kind":"keyboard","height":300,"duration":0.25,"curve":7,"holder":"gpui"}"#;

    fn show(
        opened: &mut Opened,
        (key, text): (&str, &str),
    ) {
        let (key, text) = (key.to_owned(), text.to_owned());
        opened.toast(|toasts, cx| {
            let content = ToastContent::new(ToastKind::Error, text);
            toasts.show(key, (content, ToastLifetime::Pinned), cx);
        });
    }

    fn in_a_thread() -> Route {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        route
    }

    fn end(note: &Note) -> f32 {
        note.area.y + note.area.height
    }

    #[gpui::test]
    fn a_message_is_said_to_swift_until_it_leaves(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        show(&mut opened, ("terminal", "It cannot be opened."));
        let notes = opened.said_notes();
        assert_eq!(notes.len(), 1);
        assert_eq!(notes[0].text, "It cannot be opened.");
        let id = &notes[0].id;
        opened.tell(&format!(r#"{{"kind":"dismissNote","id":"{id}"}}"#));
        assert_eq!(opened.said_notes(), []);
        assert_eq!(opened.announced(), ["It cannot be opened."]);
    }

    #[gpui::test]
    fn new_words_are_heard_and_what_was_heard_is_not_repeated(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        for (key, text) in [
            ("terminal", "one"),
            ("file-failed", "two"),
            ("terminal", "new"),
        ] {
            show(&mut opened, (key, text));
        }
        assert_eq!(opened.announced(), ["one", "two", "new"]);
        assert_eq!(opened.said_notes().len(), 2);
    }

    #[gpui::test]
    fn only_the_newest_three_are_shown(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        for key in ["a", "b", "c", "d"] {
            show(&mut opened, (key, key));
        }
        let texts: Vec<_> = opened
            .said_notes()
            .into_iter()
            .map(|note| note.text)
            .collect();
        assert_eq!(texts, ["d", "c", "b"]);
    }

    #[gpui::test]
    fn on_the_list_a_message_stands_above_the_new_thread_button(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        show(&mut opened, ("terminal", "no"));
        let button = opened.button_top().expect("the button is shown");
        assert!(end(&opened.said_notes()[0]) < button);
        opened.tell(KEYBOARD);
        opened.settle();
        assert!(end(&opened.said_notes()[0]) < 874.0 - 300.0);
    }

    #[gpui::test]
    fn on_a_thread_it_stands_above_the_message_box_and_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = open(cx, (in_a_thread(), px(402.0)));
        show(&mut opened, ("terminal", "no"));
        let lone = end(&opened.said_notes()[0]);
        opened.page_says(r#"{"sdk":1,"kind":"pane.setDock","height":152}"#);
        let above = end(&opened.said_notes()[0]);
        assert_eq!(above, 874.0 - 152.0 - 10.0);
        assert!(above < lone);
        opened.tell(KEYBOARD);
        opened.settle();
        assert_eq!(end(&opened.said_notes()[0]), above - 300.0);
    }

    #[gpui::test]
    fn on_the_code_page_it_stands_above_the_tabs_at_every_size_of_text(cx: &mut TestAppContext) {
        let mut opened = open(cx, (in_a_thread(), px(402.0)));
        opened.press("open-code-thread");
        opened.at_the_desk(|desk, cx| desk.open_file("a.rs", cx));
        show(&mut opened, ("terminal", "no"));
        for scale in [1.0, 3.0, 1.0] {
            opened.tell(&format!(
                r#"{{"kind":"surroundings","safeArea":{{"top":0,"left":0,"bottom":0,"right":0}},"dark":false,"textScale":{scale},"traits":[]}}"#
            ));
            let tabs = opened.part("tab p2").top();
            let gap = tabs - px(end(&opened.said_notes()[0]));
            assert!((gap - px(22.0)).abs() < px(1.0), "{scale}: {gap}");
        }
    }

    #[gpui::test]
    fn on_the_ipad_it_stands_in_the_column_it_is_about(cx: &mut TestAppContext) {
        let mut opened = open(cx, (in_a_thread(), px(1210.0)));
        opened.toast(|toasts, cx| {
            let content = ToastContent::new(ToastKind::Error, "of the list");
            toasts.push(content, ToastLifetime::Pinned, cx);
        });
        let list = opened.window.debug_bounds("page-threads").unwrap();
        let area = opened.said_notes()[0].area;
        assert!(px(area.x) >= list.left() && px(area.x + area.width) <= list.right());
        show(&mut opened, ("terminal", "of the code"));
        let area = opened.said_notes()[0].area;
        assert!(px(area.x) >= list.right(), "{area:?}");
    }
}

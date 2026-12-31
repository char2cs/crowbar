use gpui::{
    AnyElement, App, Bounds, ClipboardItem, Context, IntoElement as _, LongPressEvent, Pixels,
    Point, Styled as _, TouchPhase, WeakEntity, Window, canvas,
};

use crate::terminal_page::TerminalPage;
use crate::terminal_page::said::Said;
use crate::workspace::pane::document::selecting::has_words;
use crate::workspace::question::edit::Edit;

type Place = (WeakEntity<TerminalPage>, Bounds<Pixels>);

impl TerminalPage {
    pub(super) fn tapped(
        &self,
        at: Point<Pixels>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let opened = self.view.update(cx, |view, cx| view.open_link(at, cx));
        if !opened {
            window.request_virtual_keyboard();
        }
    }

    pub(super) fn held(cx: &Context<'_, Self>) -> AnyElement {
        let page = cx.weak_entity();
        canvas(
            |_, _, _| {},
            |bounds, (), window, _| listen((page, bounds), window),
        )
        .absolute()
        .inset_0()
        .into_any_element()
    }

    pub(crate) fn edit(
        &self,
        how: Edit,
        cx: &mut Context<'_, Self>,
    ) {
        let selected = self.view.read(cx).selected_text();
        if how == Edit::LookUp {
            return selected
                .into_iter()
                .for_each(|text| cx.emit(Said::LookUp(text)));
        }
        let pasted = (how == Edit::Paste).then(|| cx.read_from_clipboard());
        let held = pasted.flatten().and_then(|item| item.text());
        self.view
            .update(cx, |view, cx| match (how, selected, held) {
                (Edit::Copy | Edit::Cut, Some(text), _) => {
                    cx.write_to_clipboard(ClipboardItem::new_string(text));
                },
                (Edit::Paste, _, Some(text)) => view.paste_text(&text, cx),
                (Edit::SelectAll, ..) => view.select_all(cx),
                _ => {},
            });
    }

    fn mark(
        &self,
        at: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        self.view.update(cx, |view, cx| view.select_word_at(at, cx));
        let selected = self.view.read(cx).selected_text();
        let copy = selected.as_ref().map(|_| Edit::Copy);
        let words = selected.filter(|text| has_words(text));
        let look_up = words.map(|_| Edit::LookUp);
        let offered = [copy, look_up, Some(Edit::Paste), Some(Edit::SelectAll)];
        cx.emit(Said::Held {
            at: (at.x.into(), at.y.into()),
            offered: offered.into_iter().flatten().collect(),
        });
    }
}

fn listen(
    place: Place,
    window: &mut Window,
) {
    window.on_mouse_event(move |event: &LongPressEvent, phase, window, cx| {
        hear(&place, phase.bubble().then_some(event), window, cx);
    });
}

fn hear(
    place: &Place,
    heard: Option<&LongPressEvent>,
    window: &mut Window,
    cx: &mut App,
) {
    let (page, bounds) = place;
    let begun = heard.filter(|event| event.phase == TouchPhase::Started);
    let within = begun.filter(|event| bounds.contains(&event.position));
    let Some(event) = within.filter(|_| !window.default_prevented()) else {
        return;
    };
    window.prevent_default();
    cx.stop_propagation();
    if page
        .update(cx, |page, cx| page.mark(event.position, cx))
        .is_err()
    {
        tracing::debug!("a terminal is gone while it is held");
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_held_word_can_be_copied_and_looked_up_and_text_pasted(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        let daemon = screen.connect_terminal();
        daemon.prints("hello world");
        screen.settle();
        screen.hold("terminal", (0.05, 0.02));
        screen.pick("copy");
        assert_eq!(screen.clipboard().as_deref(), Some("hello"));
        screen.hold("terminal", (0.05, 0.02));
        screen.pick("look-up");
        assert_eq!(screen.looked_up().as_deref(), Some("hello"));
        screen.hold("terminal", (0.9, 0.5));
        assert_eq!(screen.offered(), ["paste", "select-all"]);
        screen.pick("paste");
        assert_eq!(daemon.typed(), "hello");
    }

    #[gpui::test]
    fn every_field_a_phone_can_show_tells_the_keyboard_its_length(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        assert_eq!(screen.fields_say(), [Some(4); 3]);
        screen.press("open terminal");
        let daemon = screen.connect_terminal();
        daemon.prints("$ 你好😀");
        screen.settle();
        let page = screen.terminal_page();
        let view = page.read_with(screen.cx, |page, _| page.view.clone());
        assert_eq!(screen.said_by(&view), Some(6));
        screen.open_file("a.rs");
        assert_eq!(screen.file_says(), Some("saved".len()));
    }
}

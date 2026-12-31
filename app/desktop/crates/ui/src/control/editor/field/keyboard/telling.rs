use gpui::{App, Context, FocusHandle, Focusable, Window};

use crate::control::editor::field::{Keyboard, KeyboardNews};

pub(crate) fn tell_keyboard(
    news: KeyboardNews,
    field: &FocusHandle,
    window: &mut Window,
    cx: &App,
) {
    let keyboard = cx.try_global::<Keyboard>().cloned().unwrap_or_default();
    keyboard.tell(news, field, window);
}

pub fn tell_when_done<T: Focusable>(
    news: KeyboardNews,
    field: &T,
    cx: &mut Context<'_, T>,
) {
    let (id, focus) = (cx.entity_id(), field.focus_handle(cx));
    cx.defer(move |cx| {
        cx.with_window(id, |window, cx| tell_keyboard(news, &focus, window, cx));
    });
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::control::editor::test_support::field::field;
    use crate::testing::keyboard_news;

    #[gpui::test]
    fn what_changes_while_a_field_is_busy_is_told_once_it_is_done(cx: &mut TestAppContext) {
        let (input, cx) = field(cx);
        keyboard_news(cx);
        input.update(cx, |input, cx| {
            tell_when_done(KeyboardNews::Text, input, cx);
            input.buffer.set_text("later");
        });
        assert_eq!(keyboard_news(cx), [KeyboardNews::Text]);
    }
}

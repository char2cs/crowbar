use gpui::Context;

use crate::control::editor::field::{KeyboardNews, tell_when_done};
use crate::control::editor::text_input::TextInput;
use crate::control::editor::text_input::text_input_event::TextInputEvent;

impl TextInput {
    pub(crate) fn changed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        cx.emit(TextInputEvent::Changed(self.buffer.text().to_owned()));
        self.show(KeyboardNews::Text, cx);
    }

    pub(crate) fn restart_blink(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.show(KeyboardNews::Selection, cx);
    }

    pub(crate) fn show(
        &mut self,
        news: KeyboardNews,
        cx: &mut Context<'_, Self>,
    ) {
        self.blink.restart();
        cx.notify();
        tell_when_done(news, self, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::control::editor::test_support::field::field;
    use crate::testing::keyboard_news;

    #[gpui::test]
    fn the_keyboard_is_told_what_the_app_changes(cx: &mut TestAppContext) {
        let (input, cx) = field(cx);
        cx.run_until_parked();
        keyboard_news(cx);
        input.update(cx, |input, cx| input.set_text("query", cx));
        assert_eq!(keyboard_news(cx), [KeyboardNews::Text]);
        input.update(cx, TextInput::select_all);
        assert_eq!(keyboard_news(cx), [KeyboardNews::Selection]);
        for (key, news) in [
            ("home", KeyboardNews::Selection),
            ("delete", KeyboardNews::Text),
        ] {
            cx.simulate_keystrokes(key);
            assert_eq!(keyboard_news(cx), [news], "{key}");
        }
        cx.update(gpui::Window::blur);
        input.update(cx, |input, cx| input.set_text("", cx));
        assert_eq!(keyboard_news(cx), [], "nobody types here");
    }
}

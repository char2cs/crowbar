use gpui::Context;
use ui::{KeyboardNews, tell_when_done};

use crate::view::editor_view::EditorView;

impl EditorView {
    pub(in crate::view::editor_view) fn tell_the_selection(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let selected = self.state.read(cx).selected_range();
        if selected != self.told {
            self.told = selected;
            tell_when_done(KeyboardNews::Selection, self, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Focusable as _, TestAppContext};
    use ui::KeyboardNews;
    use ui::testing::keyboard_news;

    use crate::Access;
    use crate::view::editor_view::test_support::{opened, press, state_of};

    #[gpui::test]
    fn the_keyboard_is_told_what_the_app_changes_and_nothing_else(cx: &mut TestAppContext) {
        let (view, window) = opened(("one two", None), Access::Editable, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        keyboard_news(window);
        let state = window.read(|cx| state_of(&view, cx));
        state.update(window, |_, cx| cx.notify());
        assert_eq!(keyboard_news(window), []);
        state.update(window, |state, cx| state.set_selected_range(1..3, cx));
        assert_eq!(keyboard_news(window), [KeyboardNews::Selection]);
        state.update_in(window, |state, window, cx| state.replace("wo", window, cx));
        assert!(keyboard_news(window).contains(&KeyboardNews::Text));
        press("@input::Undo", window);
        assert!(keyboard_news(window).contains(&KeyboardNews::Text));
    }
}

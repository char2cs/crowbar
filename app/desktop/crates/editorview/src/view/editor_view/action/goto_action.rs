use editor::GotoTarget;
use gpui::{App, Context, Entity, Focusable as _, Window};
use gpui_kit::base::input::Position;
use gpui_kit::component::input::EditorState;

use crate::view::editor_view::EditorView;
use crate::view::editor_view::widget::centring::reveal_target;
use crate::view::keys::GoToLine;

impl EditorView {
    pub(crate) fn go_to_line(
        &mut self,
        _: &GoToLine,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.goto.update(cx, |goto, cx| goto.open(window, cx));
    }
}

pub(crate) fn reveal_line(
    state: &Entity<EditorState>,
    line: u32,
    (window, cx): (&mut Window, &mut Context<'_, EditorView>),
) {
    let position = Position::new(line.saturating_sub(1), 0);
    state.update(cx, |state, cx| {
        state.set_cursor_position(position, window, cx);
    });
}

impl EditorView {
    #[must_use]
    pub fn target_of(
        &self,
        typed: &str,
        cx: &App,
    ) -> GotoTarget {
        GotoTarget::parse(typed, &self.state.read(cx).value())
    }

    pub fn go_to(
        &mut self,
        typed: &str,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let target = self.target_of(typed, cx);
        if reveal_target(&self.state, &target, cx).is_some() {
            window.focus(&self.focus_handle(cx), cx);
        }
    }

    pub fn reveal_lsp_position(
        &mut self,
        (line, character): (u32, u32),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let text = self.state.read(cx).text().clone();
        let position = crate::lsp::lsp_position::from_lsp(&text, Position::new(line, character));
        self.state.update(cx, |state, cx| {
            state.set_cursor_position(position, window, cx);
        });
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::Access;
    use crate::view::editor_view::test_support::opened;

    #[gpui::test]
    fn a_line_to_reveal_and_ctrl_g_put_the_caret_on_their_line(cx: &mut TestAppContext) {
        let cases = [("", 3), ("ctrl-g 2 enter", 2)];
        for (keys, line) in cases {
            let (view, window) = opened(("a\nb\nc\nd", Some(3)), Access::Editable, cx);
            window.run_until_parked();
            window.simulate_keystrokes(keys);
            assert_eq!(
                view.read_with(window, |view, cx| view.caret(cx).line),
                line,
                "{keys}"
            );
        }
    }

    #[gpui::test]
    fn a_language_server_position_past_an_emoji_puts_the_caret_on_its_character(
        cx: &mut TestAppContext
    ) {
        let (view, window) = opened(("a\n\"😀\" b", None), Access::Editable, cx);
        window.update(|window, cx| {
            view.update(cx, |view, cx| view.reveal_lsp_position((1, 5), window, cx));
        });
        assert_eq!(
            crate::view::editor_view::test_support::selected_of(&view, window),
            9..9
        );
    }
}

use std::ops::Range;

use gpui::{
    App, Bounds, ClipboardItem, ElementInputHandler, Entity, Focusable as _, InputHandler,
    IntoElement, Pixels, Point, Styled as _, TextInputConfiguration, UTF16Selection, Window,
    canvas,
};
use gpui_kit::component::input::EditorState;

pub(in crate::view::editor_view) fn layer(state: &Entity<EditorState>) -> impl IntoElement {
    let state = state.clone();
    canvas(
        |_, _, _| (),
        move |bounds, (), window, cx| {
            let editor = state.read(cx);
            let focus = editor.focus_handle(cx);
            let bounds = editor.text_bounds().unwrap_or(bounds);
            let handler = PreeditDropping::new(bounds, state.clone());
            window.handle_input(&focus, handler, cx);
        },
    )
    .absolute()
    .size_full()
}

macro_rules! pass_on {
    ($($name:ident($($given:ident: $kind:ty),*) -> $answer:ty;)*) => {$(
        fn $name(
            &mut self,
            $($given: $kind,)*
            window: &mut Window,
            cx: &mut App,
        ) -> $answer {
            self.inner.$name($($given,)* window, cx)
        }
    )*};
}

struct PreeditDropping {
    inner: ElementInputHandler<EditorState>,
}

impl PreeditDropping {
    fn new(
        bounds: Bounds<Pixels>,
        state: Entity<EditorState>,
    ) -> Self {
        Self {
            inner: ElementInputHandler::new(bounds, state),
        }
    }
}

impl InputHandler for PreeditDropping {
    fn unmark_text(
        &mut self,
        window: &mut Window,
        cx: &mut App,
    ) {
        if let Some(marked) = self.inner.marked_text_range(window, cx) {
            self.inner
                .replace_text_in_range(Some(marked), "", window, cx);
        }
        self.inner.unmark_text(window, cx);
    }

    pass_on! {
        selected_text_range(ignore_disabled: bool) -> Option<UTF16Selection>;
        marked_text_range() -> Option<Range<usize>>;
        text_for_range(
            range: Range<usize>,
            adjusted: &mut Option<Range<usize>>
        ) -> Option<String>;
        replace_text_in_range(range: Option<Range<usize>>, text: &str) -> ();
        replace_and_mark_text_in_range(
            range: Option<Range<usize>>,
            text: &str,
            selected: Option<Range<usize>>
        ) -> ();
        paste(item: ClipboardItem) -> ();
        bounds_for_range(range: Range<usize>) -> Option<Bounds<Pixels>>;
        selection_bounds_for_range(range: Range<usize>) -> Vec<Bounds<Pixels>>;
        character_index_for_point(point: Point<Pixels>) -> Option<usize>;
        set_selected_text_range(range: Range<usize>) -> ();
        text_length_utf16() -> Option<usize>;
        element_bounds() -> Option<Bounds<Pixels>>;
        accepts_text_input() -> bool;
        prefers_ime_for_printable_keys() -> bool;
        text_input_configuration() -> TextInputConfiguration;
        text_input_editable_range() -> Option<Range<usize>>;
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::view::editor_view::test_support::opened;
    use crate::{Access, EditorView};

    #[gpui::test]
    fn a_press_drops_the_composition_and_keeps_the_typed_text(cx: &mut TestAppContext) {
        let (view, window) = opened(("ab", None), Access::Editable, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        let state = window.read(|cx| view.read(cx).state.clone());
        window.update(|window, cx| {
            let mut handler = PreeditDropping::new(Bounds::default(), state);
            handler.replace_and_mark_text_in_range(None, "ni", None, window, cx);
            handler.unmark_text(window, cx);
        });
        assert_eq!(view.read_with(window, EditorView::text), "ab");
    }

    #[gpui::test]
    fn the_layer_answers_what_the_editor_behind_it_answers(cx: &mut TestAppContext) {
        let (view, window) = opened(("😀 one\n你好 teh", None), Access::Editable, cx);
        window.update(|window, cx| window.focus(&view.focus_handle(cx), cx));
        window.run_until_parked();
        let state = window.read(|cx| view.read(cx).state.clone());
        window.update(|window, cx| {
            let bounds = state.read(cx).text_bounds().unwrap_or_default();
            let mut editor = ElementInputHandler::new(bounds, state.clone());
            let mut layer = PreeditDropping::new(bounds, state);
            assert_eq!(layer.text_length_utf16(window, cx), Some(13));
            layer.set_selected_text_range(10..13, window, cx);
            let selected = layer.selected_text_range(false, window, cx);
            assert_eq!(selected.map(|selected| selected.range), Some(10..13));
            let bands = layer.selection_bounds_for_range(0..13, window, cx);
            assert_eq!(bands, editor.selection_bounds_for_range(0..13, window, cx));
            let look = layer.text_input_configuration(window, cx);
            assert_eq!(look, editor.text_input_configuration(window, cx));
            assert!(!look.autocorrect && !look.suggestions);
            assert_eq!(
                layer.text_input_editable_range(window, cx),
                editor.text_input_editable_range(window, cx)
            );
            window.blur(cx);
            let accepts = editor.accepts_text_input(window, cx);
            assert_eq!(layer.accepts_text_input(window, cx), accepts);
        });
    }
}

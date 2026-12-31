use std::ops::Range;

use gpui::{Bounds, Context, EntityInputHandler, Pixels, Point, UTF16Selection, Window};

use crate::control::editor::document::buffer::Buffer;
use crate::control::editor::text_input::{TextInput, TextInputEvent};

const RETURN: &str = "\n";

type IgnoreDisabledInput = bool;

impl EntityInputHandler for TextInput {
    fn text_for_range(
        &mut self,
        range_utf16: Range<usize>,
        actual_range: &mut Option<Range<usize>>,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> Option<String> {
        let range = self.buffer.range_from_utf16(&range_utf16);
        actual_range.replace(self.buffer.range_to_utf16(&range));
        self.buffer.text().get(range).map(str::to_owned)
    }

    fn selected_text_range(
        &mut self,
        _: IgnoreDisabledInput,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> Option<UTF16Selection> {
        Some(UTF16Selection {
            range: self.buffer.range_to_utf16(&self.buffer.selection()),
            reversed: self.buffer.is_reversed(),
        })
    }

    fn marked_text_range(
        &self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> Option<Range<usize>> {
        self.buffer
            .marked()
            .map(|range| self.buffer.range_to_utf16(&range))
    }

    fn unmark_text(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if cfg!(target_os = "linux") && self.buffer.marked().is_some() {
            self.replace_text_in_range(None, "", window, cx);
        }
        self.buffer.unmark();
    }

    fn replace_text_in_range(
        &mut self,
        range: Option<Range<usize>>,
        text: &str,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if text == RETURN {
            cx.emit(TextInputEvent::Submitted);
            return;
        }
        let range = range.map(|range| self.buffer.range_from_utf16(&range));
        self.buffer.replace(range, text);
        self.changed(cx);
    }

    fn replace_and_mark_text_in_range(
        &mut self,
        range: Option<Range<usize>>,
        text: &str,
        selected: Option<Range<usize>>,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let range = range.map(|range| self.buffer.range_from_utf16(&range));
        let selected = selected.map(|range| Buffer::with_text(text).range_from_utf16(&range));
        self.buffer.replace_and_mark(range, text, selected);
        self.changed(cx);
    }

    fn bounds_for_range(
        &mut self,
        range: Range<usize>,
        bounds: Bounds<Pixels>,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> Option<Bounds<Pixels>> {
        let line = self.layout.as_ref()?;
        let range = self.buffer.range_from_utf16(&range);
        Some(Bounds::from_corners(
            gpui::point(bounds.left() + line.x_for_index(range.start), bounds.top()),
            gpui::point(bounds.left() + line.x_for_index(range.end), bounds.bottom()),
        ))
    }

    fn character_index_for_point(
        &mut self,
        point: Point<Pixels>,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> Option<usize> {
        let local = self.bounds?.localize(&point)?;
        let line = self.layout.as_ref()?;
        let index = line.index_for_x(local.x)?;
        Some(self.buffer.utf16_offset(index))
    }

    fn text_length_utf16(
        &mut self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> Option<usize> {
        Some(self.buffer.utf16_offset(self.buffer.text().len()))
    }

    fn set_selected_text_range(
        &mut self,
        range: Range<usize>,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.buffer.select_utf16(&range);
        self.restart_blink(cx);
    }

    fn selection_bounds_for_range(
        &mut self,
        range: Range<usize>,
        bounds: Bounds<Pixels>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Vec<Bounds<Pixels>> {
        let band = self.bounds_for_range(range, bounds, window, cx);
        band.into_iter().collect()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Entity, TestAppContext, VisualTestContext};

    use super::*;
    use crate::control::editor::test_support::field::{field, text_of};

    #[gpui::test]
    fn composition_is_marked_and_replaced_by_the_committed_text(cx: &mut TestAppContext) {
        let (input, cx) = field(cx);
        let marked = input.update_in(cx, |input, window, cx| {
            input.replace_and_mark_text_in_range(None, "ni", None, window, cx);
            input.marked_text_range(window, cx)
        });
        assert_eq!(marked, Some(0..2));
        assert_eq!(text_of(&input, cx), "ni");
        input.update_in(cx, |input, window, cx| {
            input.replace_text_in_range(None, "你", window, cx);
        });
        assert_eq!(text_of(&input, cx), "你");
    }

    #[gpui::test]
    fn a_return_that_arrives_as_text_submits_and_is_not_typed(cx: &mut TestAppContext) {
        let (input, cx) = field(cx);
        let submitted = std::rc::Rc::new(std::cell::Cell::new(0));
        let seen = std::rc::Rc::clone(&submitted);
        let hear = move |_, event: &TextInputEvent, _: &mut gpui::App| {
            let presses = usize::from(matches!(event, TextInputEvent::Submitted));
            seen.set(seen.get() + presses);
        };
        let _heard = cx.update(|_, cx| cx.subscribe(&input, hear));
        input.update_in(cx, |input, window, cx| {
            input.replace_text_in_range(None, "sync", window, cx);
            input.replace_text_in_range(None, RETURN, window, cx);
        });
        assert_eq!(text_of(&input, cx), "sync");
        assert_eq!(submitted.get(), 1);
    }

    #[gpui::test]
    fn ranges_are_reported_in_utf16_units(cx: &mut TestAppContext) {
        let (input, cx) = field(cx);
        cx.simulate_input("a😀b");
        let selection = input.update_in(cx, |input, window, cx| {
            input.selected_text_range(false, window, cx)
        });
        assert_eq!(selection.map(|selection| selection.range), Some(4..4));
        let slice = input.update_in(cx, |input, window, cx| {
            input.text_for_range(1..3, &mut None, window, cx)
        });
        assert_eq!(slice.as_deref(), Some("😀"));
    }

    fn replaced(
        input: &Entity<TextInput>,
        (wrong, right): (&Range<usize>, &str),
        cx: &mut VisualTestContext,
    ) -> (Option<usize>, Option<Range<usize>>) {
        input.update_in(cx, |input, window, cx| {
            let length = input.text_length_utf16(window, cx);
            input.set_selected_text_range(wrong.clone(), window, cx);
            let selected = input.selected_text_range(false, window, cx);
            input.replace_text_in_range(Some(wrong.clone()), right, window, cx);
            (length, selected.map(|selected| selected.range))
        })
    }

    #[gpui::test]
    fn an_on_screen_keyboard_can_select_and_replace_beyond_ascii(cx: &mut TestAppContext) {
        let cases = [
            ("teh", 0..3, "the", "the"),
            ("😀 teh", 3..6, "the", "😀 the"),
            ("你好 wrld", 3..7, "world", "你好 world"),
            ("a👨‍👩‍👧b", 1..9, "", "ab"),
        ];
        for (typed, wrong, right, want) in cases {
            let (input, cx) = field(cx);
            cx.simulate_input(typed);
            let seen = replaced(&input, (&wrong, right), cx);
            let length = typed.encode_utf16().count();
            assert_eq!(seen, (Some(length), Some(wrong)), "{typed}");
            assert_eq!(text_of(&input, cx), want);
        }
    }

    #[gpui::test]
    fn a_composition_after_an_emoji_keeps_the_caret_it_was_given(cx: &mut TestAppContext) {
        let (input, cx) = field(cx);
        cx.simulate_input("😀");
        let selected = input.update_in(cx, |input, window, cx| {
            input.replace_and_mark_text_in_range(None, "你好", Some(1..2), window, cx);
            input.selected_text_range(false, window, cx)
        });
        assert_eq!(selected.map(|selected| selected.range), Some(3..4));
    }

    #[gpui::test]
    fn a_selection_is_drawn_where_its_text_is(cx: &mut TestAppContext) {
        let (input, cx) = field(cx);
        cx.simulate_input("hello");
        cx.run_until_parked();
        let (range, bands) = input.update_in(cx, |input, window, cx| {
            let bounds = input.bounds.unwrap_or_default();
            let range = input.bounds_for_range(1..3, bounds, window, cx);
            let bands = input.selection_bounds_for_range(1..3, bounds, window, cx);
            (range, bands)
        });
        assert_eq!(range.into_iter().collect::<Vec<_>>(), bands);
    }

    #[cfg(target_os = "linux")]
    #[gpui::test]
    fn a_press_drops_the_composition_and_keeps_the_typed_text(cx: &mut TestAppContext) {
        let (input, cx) = field(cx);
        cx.simulate_input("ab");
        input.update_in(cx, |input, window, cx| {
            input.replace_and_mark_text_in_range(None, "ni", None, window, cx);
            input.unmark_text(window, cx);
        });
        assert_eq!(text_of(&input, cx), "ab");
    }
}

use std::ops::Range;

use gpui::Context;
use ui::{KeyboardNews, tell_when_done};
use unicode_segmentation::UnicodeSegmentation as _;

use crate::Typing;
use crate::terminal_view::TerminalView;

const ERASE: &str = "backspace";
const RETURN: &str = "\r";

impl TerminalView {
    pub(crate) fn follow_the_line(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.settings.typing == Typing::OnKeys || self.preedit.is_some() {
            return;
        }
        let line = self.terminal.text_before_cursor();
        if line != self.line {
            self.line = line;
            tell_when_done(KeyboardNews::Text, self, cx);
        }
    }

    pub(crate) fn typed_text(&self) -> Option<String> {
        let composed = self.preedit.as_deref();
        match self.settings.typing {
            Typing::OnKeys => composed.map(str::to_owned),
            Typing::OnScreen => Some(format!("{}{}", self.line, composed.unwrap_or_default())),
        }
    }

    pub(crate) fn type_over(
        &mut self,
        range: Option<Range<usize>>,
        text: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if self.settings.typing == Typing::OnKeys {
            return self.type_if_any(text, cx);
        }
        let (erased, kept) = range.map_or_else(Default::default, |range| self.around(&range));
        for _ in 0..erased {
            self.press_key(ERASE, cx);
        }
        let text = text.replace('\n', RETURN) + &kept;
        self.type_if_any(&text, cx);
    }

    pub(crate) fn keep_composed(
        &mut self,
        composed: Option<String>,
        cx: &mut Context<'_, Self>,
    ) {
        if self.settings.typing == Typing::OnScreen {
            self.type_if_any(&composed.unwrap_or_default(), cx);
        }
    }

    fn type_if_any(
        &mut self,
        text: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if !text.is_empty() {
            self.type_text(text, cx);
        }
    }

    fn around(
        &self,
        range: &Range<usize>,
    ) -> (usize, String) {
        let units: Vec<u16> = self.line.encode_utf16().collect();
        let from = |start: usize| String::from_utf16_lossy(units.get(start..).unwrap_or_default());
        (from(range.start).graphemes(true).count(), from(range.end))
    }
}

pub(crate) fn length(text: &str) -> usize {
    text.encode_utf16().count()
}

#[cfg(test)]
mod tests {
    use gpui::{EntityInputHandler as _, TestAppContext, VisualTestContext};
    use ui::testing::keyboard_news;

    use super::*;
    use crate::Settings;
    use crate::test_support::{Harness, draw, feed, focus, open, sent, typed};

    fn on_screen<'cx>(
        cx: &'cx mut TestAppContext,
        output: &str,
    ) -> (Harness, &'cx mut VisualTestContext) {
        let (harness, cx) = open(cx);
        let settings = Settings {
            typing: Typing::OnScreen,
            ..Settings::default()
        };
        harness
            .view
            .update(cx, |view, cx| view.set_settings(settings, cx));
        focus(&harness, cx);
        feed(&harness, cx, output);
        sent(&harness);
        (harness, cx)
    }

    fn put(
        harness: &Harness,
        (range, text): (Option<Range<usize>>, &str),
        cx: &mut VisualTestContext,
    ) {
        harness.view.update_in(cx, |view, window, cx| {
            view.replace_text_in_range(range, text, window, cx);
        });
    }

    #[gpui::test]
    fn an_on_screen_keyboard_deletes_and_replaces_with_the_terminal_s_own_keys(
        cx: &mut TestAppContext
    ) {
        type Case = (
            &'static str,
            &'static str,
            Option<Range<usize>>,
            &'static str,
            &'static str,
        );
        let cases: [Case; 7] = [
            ("typing", "$ ", None, "l", "l"),
            ("return", "$ ls", None, "\n", "\r"),
            ("delete", "$ ab", Some(3..4), "", "\u{7f}"),
            ("delete an emoji", "$ 你👨‍👩‍👧", Some(3..11), "", "\u{7f}"),
            ("delete a line break", "$ a\r\n", Some(0..1), "", "\u{7f}"),
            (
                "dictation",
                "$ 你好 teh",
                Some(5..8),
                "the",
                "\u{7f}\u{7f}\u{7f}the",
            ),
            (
                "a word before the last",
                "$ teh x",
                Some(2..5),
                "the",
                "\u{7f}\u{7f}\u{7f}\u{7f}\u{7f}the x",
            ),
        ];
        for (name, output, range, text, want) in cases {
            let (harness, cx) = on_screen(cx, output);
            put(&harness, (range, text), cx);
            assert_eq!(typed(&harness), want, "{name}");
        }
    }

    #[gpui::test]
    fn what_an_on_screen_keyboard_leaves_composed_is_typed(cx: &mut TestAppContext) {
        let (harness, cx) = on_screen(cx, "$ ");
        harness.view.update_in(cx, |view, window, cx| {
            view.replace_and_mark_text_in_range(None, "你好", None, window, cx);
            view.unmark_text(window, cx);
        });
        assert_eq!(typed(&harness), "你好");
    }

    #[gpui::test]
    fn what_is_composed_stands_after_what_the_terminal_shows(cx: &mut TestAppContext) {
        let (harness, cx) = on_screen(cx, "$ 😀");
        let seen = harness.view.update_in(cx, |view, window, cx| {
            view.replace_and_mark_text_in_range(None, "ni", None, window, cx);
            let length = view.text_length_utf16(window, cx);
            let marked = view.marked_text_range(window, cx);
            let selected = view.selected_text_range(false, window, cx);
            let text = view.text_for_range(2..6, &mut None, window, cx);
            (
                length,
                marked,
                selected.map(|selected| selected.range),
                text,
            )
        });
        let want = (Some(6), Some(4..6), Some(6..6), Some("😀ni".to_owned()));
        assert_eq!(seen, want);
    }

    #[gpui::test]
    fn the_keyboard_is_told_when_the_text_before_the_cursor_changes(cx: &mut TestAppContext) {
        let (harness, cx) = on_screen(cx, "$ ");
        keyboard_news(cx);
        draw(cx);
        assert_eq!(keyboard_news(cx), [], "nothing new");
        feed(&harness, cx, "ls");
        assert_eq!(keyboard_news(cx), [KeyboardNews::Text]);
    }
}

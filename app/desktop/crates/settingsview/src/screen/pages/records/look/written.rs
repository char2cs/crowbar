use std::ops::Range;

use gpui::{HighlightStyle, StyledText};
use settings::Line;
use ui::{Surface, Theme};

const KEPT_TOGETHER: &str = " \u{b7}\u{a0}";

pub(crate) fn written(
    line: &Line,
    theme: &Theme,
) -> StyledText {
    let (text, aside) = laid_out(line);
    let muted = HighlightStyle {
        color: Some(theme.palette(Surface::Window).muted_foreground()),
        ..HighlightStyle::default()
    };
    StyledText::new(text).with_highlights(aside.map(|aside| (aside, muted)))
}

fn laid_out(line: &Line) -> (String, Option<Range<usize>>) {
    let text = line.text();
    let Some(aside) = line.aside_text() else {
        return (text.to_owned(), None);
    };
    let whole = format!("{text}{KEPT_TOGETHER}{aside}");
    let muted = text.len()..whole.len();
    (whole, Some(muted))
}

#[cfg(test)]
mod tests {
    use gpui::{ParentElement as _, Pixels, Styled as _, TestAppContext, div, px};

    use super::*;
    use crate::test_support::measure;

    #[test]
    fn only_the_aside_is_muted_and_its_dot_never_ends_a_line_without_it() {
        let (text, muted) = laid_out(&Line::plain("unknown field").aside("strict"));
        assert_eq!(text, "unknown field \u{b7}\u{a0}strict");
        assert_eq!(
            muted.and_then(|muted| text.get(muted)),
            Some(" \u{b7}\u{a0}strict")
        );
        let bare = laid_out(&Line::plain("unknown field"));
        assert_eq!(bare, ("unknown field".to_owned(), None));
    }

    fn height(
        cx: &mut TestAppContext,
        line: Line,
    ) -> Pixels {
        let bounds = measure(cx, move |window, cx| {
            let text = written(&line, &Theme::of(window, cx));
            div().w(px(400.0)).child(text)
        });
        bounds.size.height
    }

    #[gpui::test]
    fn the_aside_runs_on_in_the_line_of_the_text(cx: &mut TestAppContext) {
        let bare = height(cx, Line::plain("unknown field"));
        let with = height(cx, Line::plain("unknown field").aside("strict"));
        assert_eq!(with, bare);
    }
}

use gpui::{
    AnyElement, InteractiveElement as _, IntoElement as _, ParentElement as _, Rems, Styled as _,
    StyledText, div,
};
use settings::Line;
use ui::{Surface, Theme, text_size};

const DOT: &str = "\u{b7}";
const BETWEEN: Rems = text_size::of(11.0);

pub(crate) fn written(
    line: &Line,
    theme: &Theme,
) -> AnyElement {
    let text = StyledText::new(line.text().to_owned());
    let Some(aside) = line.aside_text() else {
        return text.into_any_element();
    };
    let muted = theme.palette(Surface::Window).muted_foreground();
    let part = |name: &'static str| div().debug_selector(move || name.to_owned());
    let dot = part("line-dot")
        .absolute()
        .left_0()
        .w(BETWEEN)
        .text_center()
        .child(DOT);
    let aside = div()
        .relative()
        .min_w_0()
        .pl(BETWEEN)
        .text_color(muted)
        .child(dot)
        .child(part("line-aside").child(aside.to_owned()));
    let text = div()
        .min_w_0()
        .pl(BETWEEN)
        .child(part("line-text").child(text));
    let parts = div().flex().flex_wrap().ml(-BETWEEN);
    div()
        .overflow_hidden()
        .child(parts.child(text).child(aside))
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, Pixels, TestAppContext, px};

    use super::*;
    use crate::test_support::drawn;

    const REASON: &str = "events: no session_start event: the CLI never says it began";
    const CODE: &str = "events.lifecycle_missing";

    struct Laid {
        whole: Bounds<Pixels>,
        text: Bounds<Pixels>,
        aside: Bounds<Pixels>,
        dot: Bounds<Pixels>,
    }

    fn laid(
        cx: &mut TestAppContext,
        (reason, width): (&'static str, f32),
    ) -> Laid {
        let cx = drawn(cx, move |window, cx| {
            let line = Line::plain(reason).aside(CODE);
            let text = written(&line, &Theme::of(window, cx));
            div().w(px(width)).text_size(px(12.0)).child(text)
        });
        let [whole, text, aside, dot] = ["probe", "line-text", "line-aside", "line-dot"]
            .map(|name| cx.debug_bounds(name).unwrap());
        Laid {
            whole,
            text,
            aside,
            dot,
        }
    }

    #[gpui::test]
    fn an_aside_that_fits_runs_on_in_the_line_of_the_text_after_a_dot(cx: &mut TestAppContext) {
        let laid = laid(cx, ("unknown field", 600.0));
        assert_eq!(laid.aside.top(), laid.text.top());
        assert_eq!(laid.whole.size.height, laid.text.size.height);
        assert!(laid.dot.left() >= laid.text.right());
        assert!(laid.dot.right() <= laid.aside.left());
        assert!(laid.whole.contains(&laid.dot.center()));
    }

    #[gpui::test]
    fn an_aside_that_does_not_fit_starts_a_line_of_its_own_without_the_dot(
        cx: &mut TestAppContext
    ) {
        for width in [400.0, 200.0] {
            let laid = laid(cx, (REASON, width));
            assert_eq!(laid.whole.size.width, px(width));
            assert_eq!(laid.aside.top(), laid.text.bottom(), "{width}");
            assert_eq!(laid.aside.left(), laid.whole.left(), "{width}");
            assert!(laid.dot.right() <= laid.whole.left(), "{width}: clipped");
        }
    }
}

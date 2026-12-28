use gpui::{Div, InteractiveElement as _, ParentElement as _, Pixels, Styled as _, div, px};
use ui::{Surface, Theme, radius, text_size};

const INSET: Pixels = px(7.0);
const PAD: Pixels = px(1.0);
const TEXT: gpui::Rems = text_size::of(10.5);
const LINE: gpui::Rems = text_size::of(15.0);

pub(super) fn tag(
    (owner, text): (&str, String),
    theme: &Theme,
) -> Div {
    let palette = theme.palette(Surface::Window);
    let selector = format!("tag-{owner}-{text}");
    div()
        .debug_selector(move || selector)
        .flex_none()
        .px(INSET)
        .py(PAD)
        .rounded(radius::FULL)
        .bg(palette.accent())
        .font_family(theme.mono_family())
        .text_size(TEXT)
        .line_height(LINE)
        .text_color(palette.muted_foreground())
        .child(text)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::measure;

    #[gpui::test]
    fn a_tag_is_one_15_pixel_line_with_a_pixel_above_and_below(cx: &mut TestAppContext) {
        let bounds = measure(cx, |window, cx| {
            tag(("row", "Custom".to_owned()), &Theme::of(window, cx))
        });
        assert_eq!(bounds.size.height, px(17.0));
    }
}

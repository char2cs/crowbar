use gpui::{AnyElement, Div, InteractiveElement as _, ParentElement, Pixels, Styled, div, px};
use ui::{ScaledText, Surface, Theme};

use crate::frame::spacing;
use crate::screen::pages::records::look::RowShape;

const IDENTITY_BASIS: Pixels = px(140.0);
const IDENTITY_GAP: Pixels = px(10.0);

pub(crate) fn row_shell(
    (source, record): (&str, &str),
    shape: RowShape,
    theme: &Theme,
) -> Div {
    let selector = format!("record-{source}-{record}");
    div()
        .debug_selector(move || selector)
        .flex()
        .flex_wrap()
        .items_center()
        .gap_x(spacing::GENEROUS)
        .gap_y(spacing::SNUG)
        .min_h(shape.height())
        .py(spacing::SNUG)
        .border_b_1()
        .border_color(theme.palette(Surface::Window).muted())
        .font_family(theme.ui_family())
        .text_size(ScaledText::Sm.size(theme))
}

pub(crate) fn identity_box() -> Div {
    div()
        .flex()
        .items_center()
        .gap(IDENTITY_GAP)
        .flex_grow(1.0)
        .flex_shrink(1.0)
        .flex_basis(IDENTITY_BASIS)
        .min_w_0()
}

pub(crate) fn controls_box(controls: Vec<AnyElement>) -> Div {
    div()
        .flex()
        .flex_wrap()
        .items_center()
        .justify_end()
        .gap(spacing::GENEROUS)
        .ml_auto()
        .max_w_full()
        .min_w_0()
        .children(controls)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::measure;

    #[gpui::test]
    fn an_empty_row_stands_as_tall_as_its_shape(cx: &mut TestAppContext) {
        let row = measure(cx, |window, cx| {
            row_shell(("hosts", "a"), RowShape::Tall, &Theme::of(window, cx))
        });
        assert_eq!(row.size.height, RowShape::Tall.height());
    }
}

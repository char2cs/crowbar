use gpui::prelude::FluentBuilder as _;
use gpui::{AnyElement, InteractiveElement as _, ParentElement, Styled, div, px};
use settings::Record;

use crate::frame::element_id;
use crate::frame::spacing;

const ROW_MIN_HEIGHT: f32 = 44.0;
const IDENTITY_BASIS: f32 = 140.0;

pub(crate) fn row_shell(
    source: &str,
    record: &Record,
) -> gpui::Stateful<gpui::Div> {
    let controlled = !record.flags().is_empty() || !record.offered_actions().is_empty();
    let selector = format!("record-{source}-{}", record.id());
    div()
        .id(element_id("record", &format!("{source}-{}", record.id())))
        .debug_selector(move || selector)
        .flex()
        .flex_wrap()
        .items_center()
        .gap_x(spacing::ROOMY)
        .gap_y(spacing::SNUG)
        .px(spacing::TIGHT)
        .py(spacing::TIGHT)
        .when(controlled, |row| {
            row.min_h(px(ROW_MIN_HEIGHT)).py(spacing::SNUG)
        })
}

pub(crate) fn identity_box() -> gpui::Div {
    div()
        .flex()
        .items_center()
        .gap(spacing::ROOMY)
        .flex_grow(1.0)
        .flex_shrink(1.0)
        .flex_basis(px(IDENTITY_BASIS))
        .min_w_0()
}

pub(crate) fn controls_box(controls: Vec<AnyElement>) -> gpui::Div {
    div()
        .flex()
        .flex_wrap()
        .items_center()
        .justify_end()
        .gap(spacing::ROOMY)
        .ml_auto()
        .max_w_full()
        .min_w_0()
        .children(controls)
}

#[cfg(test)]
mod tests {
    use gpui::{IntoElement as _, TestAppContext, px};

    use super::*;
    use crate::test_support::measure;

    #[gpui::test]
    fn a_row_with_an_action_stands_44px_tall(cx: &mut TestAppContext) {
        let record = Record::new("a", "A").flag(settings::RecordFlag::new("on", "On"));
        let row = measure(cx, move |_, _| {
            row_shell("hosts", &record).into_any_element()
        });
        assert_eq!(row.size.height, px(ROW_MIN_HEIGHT));
    }
}

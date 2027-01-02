use gpui::{Div, InteractiveElement, ParentElement, SharedString, Styled, div, px};
use sidebar::{Activity, Row, RowId};
use ui::{FlickerSpinner, Palette};

const SPINNER: f32 = 16.0;

pub(crate) fn row_spinner(
    row: &Row,
    palette: &Palette,
) -> Option<Div> {
    (row.activity == Activity::Working).then(|| spinner_of(&row.id, palette))
}

pub(crate) fn spinner_of(
    row: &RowId,
    palette: &Palette,
) -> Div {
    let id = SharedString::from(format!("spin-{}", row.as_str()));
    let spinner = FlickerSpinner::new(id).size(px(SPINNER));
    let frame = div()
        .flex_none()
        .text_color(palette.foreground())
        .debug_selector(|| "row-spinner".into());
    frame.child(spinner)
}

#[cfg(test)]
mod tests {
    use gpui::{IntoElement, TestAppContext};
    use ui::{Surface, Theme};

    use super::*;
    use crate::test_support::{chat, mount};

    #[gpui::test]
    fn a_working_rows_spinner_is_16px(cx: &mut TestAppContext) {
        let mut row = chat("Refactor");
        row.activity = Activity::Working;
        let cx = mount(cx, move |window, cx| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            div()
                .flex()
                .children(row_spinner(&row, palette).map(IntoElement::into_any_element))
        });
        let spinner = cx.debug_bounds("row-spinner").unwrap_or_default();
        assert_eq!(spinner.size, gpui::size(px(16.0), px(16.0)));
    }

    #[test]
    fn an_idle_row_has_no_spinner() {
        let palette = Theme::default().palette(Surface::Chrome);
        assert!(row_spinner(&chat("Refactor"), &palette).is_none());
    }
}

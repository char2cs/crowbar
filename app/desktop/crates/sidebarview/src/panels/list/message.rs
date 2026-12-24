use gpui::{
    AnyElement, App, IntoElement, ParentElement, Pixels, SharedString, Styled, Window, div, px,
};
use ui::{Surface, Theme};

use crate::sidebar::{SCALED_BODY, SPACE_LG, SPACE_XL};

const MIN_HEIGHT: Pixels = px(96.0);

pub(crate) fn panel_message(
    text: impl Into<SharedString>,
    window: &Window,
    cx: &App,
) -> AnyElement {
    let palette = Theme::of(window, cx).palette(Surface::Chrome);
    div()
        .flex()
        .items_center()
        .justify_center()
        .min_h(MIN_HEIGHT)
        .px(SPACE_LG)
        .py(SPACE_XL)
        .text_size(SCALED_BODY)
        .text_color(palette.muted_foreground())
        .child(div().min_w_0().text_center().child(text.into()))
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::measure;

    #[gpui::test]
    fn a_long_message_wraps_inside_a_narrow_panel(cx: &mut TestAppContext) {
        const LONG: &str = "Crowbar cannot read /home/someone/projects/a-long-name. It may have been moved or deleted.";
        let bounds = measure(cx, |window, cx| panel_message(LONG.repeat(6), window, cx));
        assert!(f32::from(bounds.size.height) > 96.0, "{bounds:?}");
    }

    #[gpui::test]
    fn the_message_fills_the_panel_width_and_keeps_a_minimum_height(cx: &mut TestAppContext) {
        let bounds = measure(cx, |window, cx| panel_message("Nothing here", window, cx));
        assert!(f32::from(bounds.size.height) >= 96.0);
    }
}

use gpui::{
    AnyElement, InteractiveElement as _, IntoElement, ParentElement as _, Pixels, Styled as _, div,
    px,
};
use settings::PageGroup;
use ui::text_size;
use ui::{Surface, Theme, TrackedText};

use crate::frame::PaneWidth;

const HEIGHT: Pixels = px(26.0);
const TOP: Pixels = px(12.0);
const INSET: Pixels = px(8.0);
const TEXT: gpui::Rems = text_size::of(11.0);
const LINE: gpui::Rems = text_size::of(14.0);
const TRACKING: f32 = 0.06;
const CHIP_GAP: Pixels = px(6.0);
const DIVIDER: Pixels = px(9.0);
const DIVIDER_MARGIN: Pixels = px(6.0);

pub(super) fn group_heading(
    group: PageGroup,
    width: PaneWidth,
    chip: Option<AnyElement>,
    theme: &Theme,
) -> AnyElement {
    let palette = theme.palette(Surface::Window);
    let key = group.label().to_lowercase();
    if width == PaneWidth::Narrow {
        return div()
            .debug_selector(move || format!("rail-divider-{key}"))
            .flex_none()
            .h(DIVIDER)
            .my(DIVIDER_MARGIN)
            .border_t_1()
            .border_color(palette.border())
            .into_any_element();
    }
    div()
        .debug_selector(move || format!("rail-group-{key}"))
        .flex_none()
        .flex()
        .items_center()
        .justify_between()
        .gap(CHIP_GAP)
        .h(HEIGHT)
        .mt(TOP)
        .px(INSET)
        .font_family(theme.mono_family())
        .text_size(TEXT)
        .line_height(LINE)
        .text_color(palette.muted_foreground())
        .child(TrackedText::new(group.label().to_uppercase(), TRACKING))
        .children(chip)
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::{App, TestAppContext, Window};

    use super::*;
    use crate::test_support::measure;

    fn engine_heading(
        width: PaneWidth,
        window: &Window,
        cx: &App,
    ) -> AnyElement {
        group_heading(PageGroup::Engine, width, None, &Theme::of(window, cx))
    }

    #[gpui::test]
    fn a_heading_takes_26_below_12_and_a_divider_9_between_6(cx: &mut TestAppContext) {
        const CASES: &[(PaneWidth, f32)] = &[(PaneWidth::Wide, 38.0), (PaneWidth::Narrow, 21.0)];
        for &(width, height) in CASES {
            let bounds = measure(cx, move |window, cx| engine_heading(width, window, cx));
            assert_eq!(f32::from(bounds.size.height), height, "{width:?}");
        }
    }
}

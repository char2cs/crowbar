use gpui::{
    Div, ElementId, InteractiveElement, MouseButton, Stateful, StyleRefinement, Styled, div, px,
};
use ui::{ClickTarget as _, radius};

use crate::panels::chats::row_elements::row_cluster::button::ButtonState;
use crate::panels::chats::row_elements::row_cluster::cluster_spec::ClusterSpec;

const BUTTON_PADDING: f32 = 6.0;
pub(crate) const VERB_ICON: f32 = 12.0;
const DISABLED_OPACITY: f32 = 0.4;

pub(crate) fn button_frame(
    id: ElementId,
    spec: &ClusterSpec<'_>,
    state: ButtonState,
) -> Stateful<Div> {
    let palette = spec.palette;
    let hovered = move |style: StyleRefinement| {
        style
            .bg(palette.sidebar_element_hover())
            .text_color(palette.foreground())
    };
    let selector = id.to_string();
    let frame = div()
        .id(id)
        .debug_selector(move || selector)
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .p(px(BUTTON_PADDING))
        .rounded(radius::LG)
        .text_color(palette.muted_foreground())
        .on_mouse_down(MouseButton::Left, |_, window, cx| {
            window.prevent_default();
            cx.stop_propagation();
        })
        .click_target();
    match state {
        ButtonState::Live => frame.cursor_pointer().hover(hovered),
        ButtonState::Inert => frame.opacity(DISABLED_OPACITY),
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{ParentElement as _, TestAppContext};
    use sidebar::Row;
    use ui::{Palette, Surface, Theme};

    use super::*;
    use crate::sidebar::RowHandler;
    use crate::test_support::{chat, mount, recording_handler};

    fn framed(
        row: &Row,
        handler: &RowHandler,
        palette: &Palette,
    ) -> Div {
        let spec = ClusterSpec {
            row,
            group: "row".into(),
            unfolded: 1.0,
            palette,
            handler: Rc::clone(handler),
        };
        let frame = button_frame(ElementId::from("frame"), &spec, ButtonState::Live)
            .child(div().size(px(VERB_ICON)))
            .debug_selector(|| "frame".into());
        div().flex().flex_row().items_start().child(frame)
    }

    #[gpui::test]
    fn a_button_frame_pads_its_icon_on_every_side(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let row = chat("Refactor");
        let cx = mount(cx, move |window, cx| {
            framed(
                &row,
                &handler,
                &Theme::of(window, cx).palette(Surface::Chrome),
            )
        });
        let frame = cx.debug_bounds("frame").unwrap_or_default();
        let side = f32::from(frame.size.width);
        assert_eq!(side, 2.0f32.mul_add(BUTTON_PADDING, VERB_ICON));
        assert_eq!(f32::from(frame.size.height), side);
    }
}

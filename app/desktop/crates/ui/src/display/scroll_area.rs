pub(crate) mod extents;
mod scrollbar;
mod thumb;
mod thumb_drag;
pub(crate) mod virtual_rows;
#[cfg(target_os = "linux")]
mod wheel_step;

use gpui::{
    AnyElement, App, ElementId, InteractiveElement, IntoElement, ParentElement, RenderOnce,
    ScrollHandle, StatefulInteractiveElement, Styled, Window, div, hsla,
};

use crate::display::scroll_area::scrollbar::Scrollbar;
#[cfg(target_os = "linux")]
use crate::display::scroll_area::wheel_step::wheel_step;
use crate::foundation::CubicBezier;
use crate::foundation::Pose;
use crate::foundation::Tween;
use crate::foundation::design::tokens::timing;
use crate::foundation::motion::state::hover;
use crate::foundation::opaque_debug;

const THUMB_ALPHA: f32 = 0.42;
const THUMB_LIGHTNESS: f32 = 0.45;

#[derive(IntoElement)]
pub struct ScrollArea {
    id: ElementId,
    handle: ScrollHandle,
    content: AnyElement,
    resting: f32,
}

impl ScrollArea {
    pub fn new(
        id: impl Into<ElementId>,
        handle: &ScrollHandle,
        content: impl IntoElement,
    ) -> Self {
        Self {
            id: id.into(),
            handle: handle.clone(),
            content: content.into_any_element(),
            resting: 0.0,
        }
    }

    #[must_use]
    pub fn marking_overflow(mut self) -> Self {
        self.resting = 1.0;
        self
    }
}

impl RenderOnce for ScrollArea {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let state = hover::track(&self.id, Pose::Off, window, cx);
        let shown = hover::position(
            &state,
            Tween::new(timing::MENU, CubicBezier::DEFAULT),
            window,
            cx,
        );
        let color = hsla(0.0, 0.0, THUMB_LIGHTNESS, THUMB_ALPHA).opacity(shown.max(self.resting));
        div()
            .id(self.id.clone())
            .relative()
            .flex()
            .flex_col()
            .size_full()
            .min_h_0()
            .on_hover(hover::listener(&state))
            .child(
                div()
                    .id((self.id.clone(), "viewport"))
                    .size_full()
                    .overflow_y_scroll()
                    .track_scroll(&self.handle)
                    .child(wheel_step(&self.handle))
                    .child(self.content),
            )
            .child(div().absolute().inset_0().child(Scrollbar::new(
                (self.id, "bar").into(),
                self.handle,
                color,
            )))
    }
}

opaque_debug!(ScrollArea);

#[cfg(not(target_os = "linux"))]
fn wheel_step(_: &ScrollHandle) -> impl IntoElement {
    gpui::Empty
}

#[cfg(test)]
mod tests {
    use gpui::{
        Modifiers, MouseButton, ParentElement, ScrollHandle, Styled, TestAppContext, div, point, px,
    };

    use super::*;
    use crate::testing::test_support::probe::{measure, open};

    const VIEW: f32 = 400.0;
    const CONTENT: f32 = 12_000.0;
    const THUMB_TRAVEL: f32 = VIEW - 8.0 - 24.0;

    #[gpui::test]
    fn viewport_keeps_its_size_and_content_scrolls(cx: &mut TestAppContext) {
        let handle = ScrollHandle::new();
        let probe = handle.clone();
        let bounds = measure(cx, move |_, _| {
            let tall = div().h(px(600.0)).w(px(100.0));
            div()
                .h(px(100.0))
                .w(px(100.0))
                .child(ScrollArea::new("sa", &probe, tall))
        });
        assert_eq!(
            (f32::from(bounds.size.width), f32::from(bounds.size.height)),
            (100.0, 100.0)
        );
        assert!(
            f32::from(handle.max_offset().y) > 400.0,
            "content is taller than the viewport"
        );
    }

    fn under_a_ceiling(
        cx: &mut TestAppContext,
        content: f32,
    ) -> (f32, f32) {
        let handle = ScrollHandle::new();
        let probe = handle.clone();
        let bounds = measure(cx, move |_, _| {
            let area = ScrollArea::new("sa", &probe, div().h(px(content)));
            let column = div().flex().flex_col().w(px(100.0)).max_h(px(100.0));
            column.child(div().flex().flex_col().min_h_0().child(area))
        });
        (bounds.size.height.into(), handle.max_offset().y.into())
    }

    #[gpui::test]
    fn it_is_as_tall_as_its_content_until_a_ceiling_makes_it_scroll(cx: &mut TestAppContext) {
        assert_eq!(under_a_ceiling(cx, 60.0), (60.0, 0.0));
        assert_eq!(under_a_ceiling(cx, 600.0), (100.0, 500.0));
    }

    #[gpui::test]
    fn a_thumb_drag_follows_the_pointer_through_every_frame(cx: &mut TestAppContext) {
        let handle = ScrollHandle::new();
        let probe = handle.clone();
        let cx = open(cx, move |_, _| {
            let tall = div().h(px(CONTENT)).w(px(100.0));
            div()
                .h(px(VIEW))
                .w(px(100.0))
                .child(ScrollArea::new("sa", &probe, tall))
        });
        let area = cx.debug_bounds("probe").expect("the area");
        let grip = point(area.left() + px(93.0), area.top() + px(10.0));
        cx.simulate_mouse_move(grip, None, Modifiers::none());
        cx.simulate_mouse_down(grip, MouseButton::Left, Modifiers::none());
        for pulled in [25.0, 50.0, 100.0] {
            let at = grip + point(px(0.0), px(pulled));
            cx.simulate_mouse_move(at, Some(MouseButton::Left), Modifiers::none());
            let want = pulled / THUMB_TRAVEL * (CONTENT - VIEW);
            let got = -f32::from(handle.offset().y);
            assert!((got - want).abs() < 1.0, "pulled {pulled}: {got} vs {want}");
        }
    }
}

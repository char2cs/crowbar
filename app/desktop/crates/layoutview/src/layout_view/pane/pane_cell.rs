use std::rc::Rc;

use gpui::{
    AnyElement, App, ElementId, Hsla, InteractiveElement, IntoElement, MouseButton, ParentElement,
    RenderOnce, SharedString, StatefulInteractiveElement, Styled, Window, div, px,
};
use layout::Rect;
use protocol::PaneId;
use ui::{Appearance, Palette, Surface, Theme};

use crate::geometry::insets::Insets;
use crate::layout_view::pane::hover_route::route;
use crate::layout_view::pane::pane_ground::ground;

use crate::geometry::pane_frame::PaneFrame;
use crate::layout_view::pane::pane_handle::PaneHandle;
use crate::layout_view::pane::ring_paint::RingPaint;

const RING_WIDTH_LIGHT: f32 = 2.0;
const RING_WIDTH_DARK: f32 = 1.0;
const DRAG_TINT: f32 = 0.08;

pub(crate) type CellAction = Rc<dyn Fn(&mut Window, &mut App)>;

#[derive(IntoElement)]
pub(crate) struct PaneCell {
    pub(crate) group: PaneId,
    pub(crate) slot: Rect,
    pub(crate) frame: PaneFrame,
    pub(crate) content: AnyElement,
    pub(crate) ring_opacity: f32,
    pub(crate) dragging: bool,
    pub(crate) handle: Option<PaneHandle>,
    pub(crate) on_enter: CellAction,
    pub(crate) on_leave: CellAction,
    pub(crate) on_press: CellAction,
}

impl RenderOnce for PaneCell {
    fn render(
        self,
        _window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = &Theme::of(cx).palette(Surface::Window);
        let frame = self.frame;
        let (enter, leave, press) = (self.on_enter, self.on_leave, self.on_press);
        let id = ElementId::from(SharedString::from(self.group.as_str().to_owned()));
        let at = handle_rect(&frame);
        let seat = (at.x - self.slot.x, at.y - self.slot.y);
        div()
            .id(id)
            .absolute()
            .left(px(self.slot.x))
            .top(px(self.slot.y))
            .w(px(self.slot.width))
            .h(px(self.slot.height))
            .on_hover(move |hovered, window, cx| {
                route([&leave, &enter], usize::from(*hovered), window, cx);
            })
            .on_mouse_down(MouseButton::Left, move |_, window, cx| press(window, cx))
            .child(
                pane_box(&frame, self.slot, palette)
                    .child(self.content)
                    .children(self.dragging.then(|| tint(palette))),
            )
            .child(ring(
                &frame,
                self.slot,
                &RingPaint {
                    accent: palette.pane_accent(),
                    width: ring_width(cx),
                    opacity: self.ring_opacity,
                },
            ))
            .children(self.handle.map(|handle| seated(handle, seat)))
    }
}

fn seated(
    handle: PaneHandle,
    (left, top): (f32, f32),
) -> impl IntoElement {
    let (width, height) = PaneHandle::size();
    div()
        .absolute()
        .left(px(left))
        .top(px(top))
        .w(px(width))
        .h(px(height))
        .child(handle)
}

fn tint(palette: &Palette) -> gpui::Div {
    div()
        .debug_selector(|| "pane-drag-tint".into())
        .absolute()
        .inset_0()
        .bg(palette.secondary().opacity(DRAG_TINT))
}

pub(crate) fn pane_box(
    frame: &PaneFrame,
    slot: Rect,
    palette: &Palette,
) -> gpui::Div {
    framed(frame, slot, palette.pane_chrome_bg()).overflow_hidden()
}

pub(crate) fn handle_rect(frame: &PaneFrame) -> Rect {
    let (width, height) = PaneHandle::size();
    Rect {
        x: frame.outer.x + (frame.outer.width - width) / 2.0,
        y: frame.outer.y,
        width,
        height,
    }
}

fn ring_width(cx: &App) -> f32 {
    match Theme::of(cx).appearance() {
        Appearance::Light => RING_WIDTH_LIGHT,
        Appearance::Dark => RING_WIDTH_DARK,
    }
}

fn ring(
    frame: &PaneFrame,
    slot: Rect,
    paint: &RingPaint,
) -> gpui::Div {
    let RingPaint {
        accent,
        width,
        opacity,
    } = *paint;
    let Insets {
        left,
        top,
        right,
        bottom,
    } = frame.ring;
    framed(frame, slot, gpui::transparent_black())
        .border_l(px(width * left))
        .border_t(px(width * top))
        .border_r(px(width * right))
        .border_b(px(width * bottom))
        .border_color(accent)
        .opacity(opacity)
}

fn framed(
    frame: &PaneFrame,
    slot: Rect,
    fill: Hsla,
) -> gpui::Div {
    let at = Rect {
        x: frame.outer.x - slot.x,
        y: frame.outer.y - slot.y,
        ..frame.outer
    };
    ground((at, frame.radius), fill)
}

#[cfg(test)]
mod tests {
    use layout::Rect;

    use gpui::TestAppContext;
    use ui::{SpaceTint, Vibrancy};

    use super::*;
    use crate::geometry::chrome_context::ChromeContext;
    use crate::test_support::{layout_of, open, settings_layout};

    #[test]
    fn the_handle_sits_centred_on_the_top_edge_of_the_box() {
        let slot = Rect {
            x: 0.0,
            y: 0.0,
            width: 400.0,
            height: 300.0,
        };
        let frame = PaneFrame::new(slot, slot, ChromeContext::default());
        let at = handle_rect(&frame);
        let (width, _) = PaneHandle::size();
        assert_eq!(
            at.x,
            frame.outer.x + (frame.outer.width - width) / 2.0,
            "centred"
        );
        assert_eq!(at.y, frame.outer.y, "on the top edge");
    }

    fn see_through() -> Theme {
        let tint = SpaceTint::of(gpui::rgb(0x0011_2233), Appearance::Dark).with_pane_alpha(0.5);
        Theme::default()
            .with_vibrancy(Vibrancy::Translucent)
            .with_tint(tint)
    }

    fn alphas_in_the_middle(window: &mut Window) -> Vec<f32> {
        let size = window.viewport_size();
        let middle = gpui::point(size.width / 2.0, size.height * 0.75);
        let at = gpui::point(
            middle.x.scale(window.scale_factor()),
            middle.y.scale(window.scale_factor()),
        );
        window
            .painted_quads()
            .into_iter()
            .filter(|quad| quad.bounds.contains(&at))
            .filter_map(|quad| quad.background.as_solid())
            .map(|fill| fill.a)
            .filter(|alpha| *alpha > 0.0)
            .collect()
    }

    #[gpui::test]
    fn every_pane_paints_one_fill_as_see_through_as_the_space_asks(cx: &mut TestAppContext) {
        let cases = [
            ("an empty stage", layout::Layout::default()),
            ("a chat", layout_of("a", &[])),
            ("a pane that is only an editor", settings_layout()),
        ];
        for (name, layout) in cases {
            let harness = open(cx, &layout);
            harness.cx.update(|_, cx| cx.set_global(see_through()));
            harness.cx.update(|window, _| window.refresh());
            harness.cx.run_until_parked();
            let seen = harness.cx.update(|window, _| alphas_in_the_middle(window));
            assert_eq!(seen, [0.5], "{name}");
        }
    }

    #[test]
    fn the_ring_is_two_pixels_in_light_mode_and_one_in_dark() {
        assert_eq!(RING_WIDTH_LIGHT, 2.0, "light");
        assert_eq!(RING_WIDTH_DARK, 1.0, "dark");
    }
}

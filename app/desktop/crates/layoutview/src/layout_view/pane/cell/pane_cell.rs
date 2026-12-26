use std::rc::Rc;

use gpui::{
    AnyElement, App, ElementId, Hsla, InteractiveElement, IntoElement, MouseButton, ParentElement,
    RenderOnce, SharedString, StatefulInteractiveElement, Styled, Window, div, px,
};
use layout::Rect;
use protocol::PaneId;
use ui::{ClickTarget as _, Palette, Surface, Theme, stroke};

use crate::geometry::chrome::insets::Insets;
use crate::layout_view::pane::cell::pane_ground::ground;
use crate::layout_view::pane::hover::hover_route::route;

use crate::geometry::pane_frame::PaneFrame;
use crate::layout_view::pane::handle::pane_handle::PaneHandle;

const DRAG_TINT: f32 = 0.08;

pub(crate) type CellAction = Rc<dyn Fn(&mut Window, &mut App)>;

pub(crate) type PressableParts = [Option<(Rect, PaneId)>; 2];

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
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = &Theme::of(window, cx).palette(Surface::Window);
        let frame = self.frame;
        let (enter, leave, press) = (self.on_enter, self.on_leave, self.on_press);
        let id = ElementId::from(SharedString::from(self.group.as_str().to_owned()));
        let reveal = self.handle.as_ref().map_or(0.0, |handle| handle.reveal);
        let at = handle_rect(&frame, reveal);
        let seat = (at.x - self.slot.x, at.y - self.slot.y);
        div()
            .id(id)
            .absolute()
            .left(px(self.slot.x))
            .top(px(self.slot.y))
            .w(px(self.slot.width))
            .h(px(self.slot.height))
            .click_target()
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
                (palette.pane_accent(), self.ring_opacity),
            ))
            .children(self.handle.map(|handle| seated(handle, seat)))
    }
}

fn seated(
    handle: PaneHandle,
    (left, top): (f32, f32),
) -> impl IntoElement {
    let (width, height) = PaneHandle::size(handle.reveal);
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
        .bg(palette.pane_accent().opacity(DRAG_TINT))
}

pub(crate) fn pane_box(
    frame: &PaneFrame,
    slot: Rect,
    palette: &Palette,
) -> gpui::Div {
    framed(frame, slot, palette.pane_chrome_bg()).overflow_hidden()
}

pub(crate) fn handle_rect(
    frame: &PaneFrame,
    reveal: f32,
) -> Rect {
    let (width, height) = PaneHandle::size(reveal);
    Rect {
        x: frame.outer.x + (frame.outer.width - width) / 2.0,
        y: frame.outer.y,
        width,
        height,
    }
}

fn ring(
    frame: &PaneFrame,
    slot: Rect,
    (accent, opacity): (Hsla, f32),
) -> gpui::Div {
    let width = f32::from(stroke::HAIRLINE);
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
    use ui::{Appearance, SpaceLook, SpaceTint, Vibrancy};

    use super::*;
    use crate::geometry::chrome::chrome_context::ChromeContext;
    use crate::geometry::chrome::sidebar_edge::SidebarEdge;
    use crate::test_support::{FakeSource, layout_of, open, open_with, settings_layout};

    #[test]
    fn the_handle_sits_centred_on_the_top_edge_of_the_box() {
        let slot = Rect {
            x: 0.0,
            y: 0.0,
            width: 400.0,
            height: 300.0,
        };
        let frame = PaneFrame::new(slot, slot, ChromeContext::default());
        let at = handle_rect(&frame, 0.0);
        let (width, _) = PaneHandle::size(0.0);
        assert_eq!(
            at.x,
            frame.outer.x + (frame.outer.width - width) / 2.0,
            "centred"
        );
        assert_eq!(at.y, frame.outer.y, "on the top edge");
    }

    fn see_through(
        window: &Window,
        cx: &mut App,
    ) {
        let tint = SpaceTint::of(gpui::rgb(0x0011_2233), Appearance::Dark).with_pane_alpha(0.5);
        Theme::default()
            .with_vibrancy(Vibrancy::Translucent)
            .install(cx);
        Theme::wear(window.window_handle().window_id(), SpaceLook::new(tint), cx);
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
            harness.cx.update(|window, cx| see_through(window, cx));
            harness.cx.update(|window, _| window.refresh());
            harness.cx.run_until_parked();
            let seen = harness.cx.update(|window, _| alphas_in_the_middle(window));
            assert_eq!(seen, [0.5], "{name}");
        }
    }

    fn pane_top_corners(
        cx: &mut TestAppContext,
        (sidebar, joined): (SidebarEdge, (f32, f32)),
    ) -> (f32, f32) {
        let source = FakeSource::starting_at_first_tab().joined(joined);
        let harness = open_with(cx, &layout_of("a", &[]), source);
        let chrome = ChromeContext {
            sidebar,
            ..ChromeContext::default()
        };
        harness
            .view
            .update(harness.cx, |view, cx| view.set_chrome(chrome, cx));
        harness.cx.run_until_parked();
        harness.cx.update(|window, _| window_wide_radii(window))
    }

    fn window_wide_radii(window: &mut Window) -> (f32, f32) {
        let scale = window.scale_factor();
        let width = window.viewport_size().width.scale(scale);
        let quads = window.painted_quads().into_iter();
        let panes = quads.filter(|quad| quad.bounds.size.width == width);
        let radii = panes.map(|quad| quad.corner_radii);
        radii.fold((0.0, 0.0), |(left, right), radii| {
            let (a, b) = (radii.top_left.as_f32(), radii.top_right.as_f32());
            (f32::max(left, a / scale), f32::max(right, b / scale))
        })
    }

    #[gpui::test]
    fn a_pane_s_top_corner_squares_as_far_as_the_tab_above_has_merged_with_it(
        cx: &mut TestAppContext
    ) {
        let (left, right) = (SidebarEdge::Left, SidebarEdge::Right);
        let cases = [
            ((left, (0.0, 0.0)), (16.0, 0.0)),
            ((left, (0.5, 0.0)), (8.0, 0.0)),
            ((left, (1.0, 0.0)), (0.0, 0.0)),
            ((right, (0.0, 0.0)), (0.0, 16.0)),
            ((right, (0.0, 0.5)), (0.0, 8.0)),
            ((right, (0.0, 1.0)), (0.0, 0.0)),
        ];
        for (case, expected) in cases {
            assert_eq!(pane_top_corners(cx, case), expected, "{case:?}");
        }
    }
}

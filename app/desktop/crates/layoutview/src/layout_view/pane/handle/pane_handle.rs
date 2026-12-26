use std::rc::Rc;

use crate::host::pane::pane_source::PaneSource;
use crate::layout_view::pane::handle::grip_ghost::GripGhost;
use crate::layout_view::pane::handle::handle_button::{HandleAction, HandleButton};
use crate::layout_view::pane::hover::hover_route::route;
use gpui::{
    App, CursorStyle, Div, ElementId, Hsla, InteractiveElement, IntoElement, MouseButton,
    ParentElement, RenderOnce, SharedString, StatefulInteractiveElement, Styled, Window, div, px,
};
use layout::DragSubject;
use protocol::PaneId;
use ui::{ClickTarget as _, Icon, IconName, Surface, Theme, Tooltip, shadow};

const WIDTH: f32 = 69.0;
const HEIGHT: f32 = 21.0;
const NUB: f32 = 5.0;
const BUTTON: f32 = 12.0;
const GAP: f32 = 9.0;
const SIDE_PADDING: f32 = 7.5;
const TOP_PADDING: f32 = 5.0;
const BOTTOM_PADDING: f32 = 4.0;
const BOTTOM_RADIUS: f32 = 8.0;
const GRIP: f32 = 10.0;
const DETACH: f32 = 10.0;
const CLOSE: f32 = 8.0;

#[derive(Clone, IntoElement)]
pub(crate) struct PaneHandle {
    pub(crate) pane: PaneId,
    pub(crate) source: Rc<dyn PaneSource>,
    pub(crate) opacity: f32,
    pub(crate) reveal: f32,
    pub(crate) on_detach: HandleAction,
    pub(crate) on_close: Option<HandleAction>,
    pub(crate) on_hover: [HandleAction; 2],
}

impl PaneHandle {
    pub(crate) fn size(reveal: f32) -> (f32, f32) {
        (WIDTH, NUB + (HEIGHT - NUB) * reveal)
    }
}

impl RenderOnce for PaneHandle {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let ink = palette.primary_foreground();
        let name = self.pane.as_str().to_owned();
        let [leave, enter] = self.on_hover;
        let buttons = row()
            .child(Tooltip::new(
                element_id(&name, "tip-grip"),
                "Drag this chat",
                grip(self.pane, self.source, ink),
            ))
            .child(detach_button(&name, ink, self.on_detach))
            .children(self.on_close.map(|action| close_button(&name, ink, action)));
        div()
            .id(element_id(&name, "handle"))
            .debug_selector(|| "pane-handle".into())
            .on_hover(move |hovered, window, cx| {
                route([&leave, &enter], usize::from(*hovered), window, cx);
            })
            .relative()
            .size_full()
            .overflow_hidden()
            .rounded_b(px(BOTTOM_RADIUS))
            .bg(palette.primary())
            .shadow(shadow::handle())
            .opacity(self.opacity)
            .child(buttons)
    }
}

fn row() -> Div {
    div()
        .absolute()
        .bottom_0()
        .left_0()
        .w(px(WIDTH))
        .h(px(HEIGHT))
        .flex()
        .items_start()
        .justify_center()
        .gap(px(GAP))
        .px(px(SIDE_PADDING))
        .pt(px(TOP_PADDING))
        .pb(px(BOTTOM_PADDING))
}

fn detach_button(
    pane: &str,
    ink: Hsla,
    action: HandleAction,
) -> impl IntoElement {
    let spec = HandleButton {
        kind: "detach",
        tip: "Open in its own tab",
        glyph: (IconName::ArrowsOutSimple, DETACH),
        ink,
        action,
    };
    button(pane, spec)
}

fn close_button(
    pane: &str,
    ink: Hsla,
    action: HandleAction,
) -> impl IntoElement {
    let spec = HandleButton {
        kind: "close",
        tip: "Close this chat",
        glyph: (IconName::X, CLOSE),
        ink,
        action,
    };
    button(pane, spec)
}

fn element_id(
    pane: &str,
    kind: &'static str,
) -> ElementId {
    ElementId::from((ElementId::from(SharedString::from(pane.to_owned())), kind))
}

fn grip(
    pane: PaneId,
    source: Rc<dyn PaneSource>,
    ink: Hsla,
) -> impl IntoElement {
    div()
        .id(element_id(pane.as_str(), "handle-grip"))
        .size(px(BUTTON))
        .flex()
        .items_center()
        .justify_center()
        .cursor(CursorStyle::OpenHand)
        .on_drag(DragSubject::Pane(pane.clone()), move |_, held, _, cx| {
            GripGhost::lift((pane.clone(), Rc::clone(&source)), held, cx)
        })
        .child(
            Icon::new(IconName::DotsSixVerticalBold)
                .size(px(GRIP))
                .rotate(std::f32::consts::FRAC_PI_2)
                .color(ink),
        )
}

fn button(
    pane: &str,
    spec: HandleButton,
) -> impl IntoElement {
    let HandleButton {
        kind,
        tip,
        glyph: (icon, size),
        ink,
        action,
    } = spec;
    let face = div()
        .id(element_id(pane, kind))
        .size(px(BUTTON))
        .flex()
        .items_center()
        .justify_center()
        .cursor(CursorStyle::PointingHand)
        .click_target()
        .on_mouse_down(MouseButton::Left, move |_, window, cx| action(window, cx))
        .child(Icon::new(icon).size(px(size)).color(ink));
    Tooltip::new(element_id(pane, tip), tip, face)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_handle_opens_from_a_nub_to_sixty_nine_by_twenty_one() {
        let cases = [(0.0, 5.0), (0.5, 13.0), (1.0, 21.0)];
        for (reveal, height) in cases {
            assert_eq!(PaneHandle::size(reveal), (69.0, height), "{reveal}");
        }
    }

    #[test]
    fn the_buttons_and_gaps_add_up_to_the_width() {
        let inner = 3.0 * BUTTON + 2.0 * GAP;
        assert_eq!(
            inner + 2.0 * SIDE_PADDING,
            WIDTH,
            "inner width plus padding"
        );
        assert_eq!(
            BUTTON + TOP_PADDING + BOTTOM_PADDING,
            HEIGHT,
            "button height plus padding"
        );
    }
}

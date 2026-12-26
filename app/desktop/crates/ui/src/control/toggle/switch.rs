use gpui::prelude::FluentBuilder;
use gpui::{
    App, BoxShadow, ElementId, InteractiveElement, IntoElement, MouseButton, ParentElement,
    RenderOnce, StatefulInteractiveElement, Styled, Window, div, point, px,
};

use crate::control::toggle::handler::Handler;
use crate::foundation::ClickTarget as _;
use crate::foundation::CubicBezier;
use crate::foundation::Glide;
use crate::foundation::Motion;
use crate::foundation::Pose;
use crate::foundation::SPRING;
use crate::foundation::Surface;
use crate::foundation::Theme;
use crate::foundation::Tween;
use crate::foundation::design::tokens::space::radius;
use crate::foundation::design::tokens::timing;
use crate::foundation::focus_ring;
use crate::foundation::interaction::focus::modality::kept_focus::kept_focus;
use crate::foundation::mix;
use crate::foundation::motion::adapters::clock;
use crate::foundation::motion::state::hover;
use crate::foundation::opaque_debug;

const TRACK_WIDTH: f32 = 34.0;
const TRACK_HEIGHT: f32 = 20.0;
const THUMB: f32 = 16.0;
const INSET: f32 = 2.0;
const TRAVEL: f32 = 14.0;
const DISABLED_OPACITY: f32 = 0.64;
const KNOB_ALPHA: f32 = 77.0 / 255.0;
const KNOB_BLUR: f32 = 3.0;
const THUMB_SLIDE: std::time::Duration = std::time::Duration::from_millis(200);

#[derive(IntoElement)]
pub struct Switch {
    id: ElementId,
    checked: bool,
    disabled: bool,
    surface: Surface,
    on_change: Option<Handler>,
}

impl Switch {
    pub fn new(
        id: impl Into<ElementId>,
        checked: impl Into<Pose>,
    ) -> Self {
        Self {
            id: id.into(),
            checked: bool::from(checked.into()),
            disabled: false,
            surface: Surface::default(),
            on_change: None,
        }
    }

    #[must_use]
    pub fn disabled(mut self) -> Self {
        self.disabled = true;
        self
    }

    #[must_use]
    pub fn on(
        mut self,
        surface: Surface,
    ) -> Self {
        self.surface = surface;
        self
    }

    #[must_use]
    pub fn on_change(
        mut self,
        handler: impl Fn(Pose, &mut Window, &mut App) + 'static,
    ) -> Self {
        self.on_change = Some(Box::new(handler));
        self
    }
}

fn thumb(offset: f32) -> gpui::Div {
    div()
        .debug_selector(|| "switch-thumb".to_owned())
        .size(px(THUMB))
        .flex_none()
        .ml(px(TRAVEL * offset))
        .rounded(radius::FULL)
        .bg(gpui::white())
        .shadow(vec![BoxShadow {
            color: gpui::black().opacity(KNOB_ALPHA),
            offset: point(px(0.0), px(1.0)),
            blur_radius: px(KNOB_BLUR),
            spread_radius: px(0.0),
            inset: false,
        }])
}

fn slid(
    id: &ElementId,
    target: f32,
    (window, cx): (&mut Window, &mut App),
) -> f32 {
    let now = clock::now();
    let state = window.use_keyed_state((id.clone(), "slide"), cx, |_, _| {
        Glide::resting(target, THUMB_SLIDE, SPRING)
    });
    let motion = Motion::of(cx);
    let glide = state.update(cx, |glide, _| {
        glide.go_to(target, now, motion);
        *glide
    });
    if glide.is_running(now, motion) {
        window.request_animation_frame();
    }
    glide.value(now, motion)
}

impl RenderOnce for Switch {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let focus = kept_focus(&self.id, window, cx);
        let rung = crate::Modality::rings(&focus, window, cx);
        let palette = &Theme::of(window, cx).palette(self.surface);
        let pose = Pose::from(self.checked);
        let state = hover::track(&self.id, pose, window, cx);
        state.update(cx, |s, cx| s.set(pose, cx));
        let target = f32::from(u8::from(self.checked));
        let slide = slid(&self.id, target, (window, &mut *cx));
        let fade = hover::position(
            &state,
            Tween::new(timing::SLOW, CubicBezier::DEFAULT),
            window,
            cx,
        );
        let (checked, enabled) = (self.checked, !self.disabled);
        div()
            .id(self.id)
            .flex()
            .flex_none()
            .items_center()
            .w(px(TRACK_WIDTH))
            .h(px(TRACK_HEIGHT))
            .p(px(INSET))
            .rounded(radius::FULL)
            .bg(mix(palette.accent(), palette.primary(), fade))
            .when(enabled, |d| d.cursor_pointer().track_focus(&focus))
            .when(!enabled, |d| d.opacity(DISABLED_OPACITY))
            .when(rung, |d| d.shadow(focus_ring(palette)))
            .on_mouse_down(MouseButton::Left, |_, window, _| window.prevent_default())
            .child(thumb(slide))
            .when_some(self.on_change.filter(|_| enabled), move |d, handler| {
                d.on_click(move |_, window, cx| handler(Pose::from(!checked), window, cx))
            })
            .click_target()
    }
}

opaque_debug!(Switch);

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{TestAppContext, point, px};

    use super::*;
    use crate::testing::test_support::probe::{measure, open};

    #[gpui::test]
    fn the_knob_rests_two_pixels_in_from_either_end(cx: &mut TestAppContext) {
        const CASES: &[(Pose, f32)] = &[(Pose::Off, 2.0), (Pose::On, 16.0)];
        for &(checked, left) in CASES {
            let cx = open(cx, move |_, _| Switch::new("s", checked));
            let knob = cx.debug_bounds("switch-thumb").unwrap_or_default();
            let placed = (f32::from(knob.left()), f32::from(knob.top()));
            assert_eq!(placed, (left, 2.0), "{checked:?}");
        }
    }

    #[gpui::test]
    fn track_is_thirty_four_by_twenty(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, _| Switch::new("s", true));
        assert_eq!(
            (f32::from(bounds.size.width), f32::from(bounds.size.height)),
            (34.0, 20.0)
        );
    }

    fn requested(
        cx: &mut TestAppContext,
        checked: Pose,
    ) -> Option<bool> {
        let seen = Rc::new(Cell::new(None));
        let sink = Rc::clone(&seen);
        let cx = open(cx, move |_, _| {
            let sink = Rc::clone(&sink);
            Switch::new("s", checked)
                .on_change(move |value, _, _| sink.set(Some(bool::from(value))))
        });
        cx.simulate_click(point(px(10.0), px(9.0)), gpui::Modifiers::none());
        seen.get()
    }

    #[gpui::test]
    fn click_requests_the_opposite_value(cx: &mut TestAppContext) {
        const CASES: &[(Pose, Option<bool>)] = &[(Pose::On, Some(false)), (Pose::Off, Some(true))];
        for &(checked, expected) in CASES {
            assert_eq!(requested(cx, checked), expected, "checked {checked:?}");
        }
    }

    #[gpui::test]
    fn disabled_switch_ignores_clicks(cx: &mut TestAppContext) {
        let seen = Rc::new(Cell::new(false));
        let sink = Rc::clone(&seen);
        let cx = open(cx, move |_, _| {
            let sink = Rc::clone(&sink);
            Switch::new("s", true)
                .disabled()
                .on_change(move |_, _, _| sink.set(true))
        });
        cx.simulate_click(point(px(10.0), px(9.0)), gpui::Modifiers::none());
        assert!(!seen.get());
    }
}

use std::time::Duration;

use gpui::{App, Div, ElementId, Entity, Stateful, StatefulInteractiveElement, Window};
use ui::{CubicBezier, Glide, Motion, Pose};

const WASH_FADE: Duration = Duration::from_millis(100);

pub(crate) fn row_hover(
    id: &ElementId,
    window: &mut Window,
    cx: &mut App,
) -> Entity<Pose> {
    window.use_keyed_state((id.clone(), "hovered"), cx, |_, _| Pose::Off)
}

pub(crate) fn hovered_by(
    shell: Stateful<Div>,
    hover: &Entity<Pose>,
) -> Stateful<Div> {
    let hover = hover.clone();
    shell.on_hover(move |hovered, _, cx| set(&hover, Pose::from(*hovered), cx))
}

pub(crate) fn wash_share(
    hover: &Entity<Pose>,
    window: &mut Window,
    cx: &mut App,
) -> f32 {
    let target = f32::from(u8::from(*hover.read(cx) == Pose::On));
    let state = window.use_keyed_state(("wash", hover.entity_id()), cx, |_, _| {
        Glide::resting(target, WASH_FADE, CubicBezier::EASE)
    });
    let (now, motion) = (cx.background_executor().now(), Motion::of(cx));
    let glide = state.update(cx, |glide, _| {
        glide.go_to(target, now, motion);
        *glide
    });
    if glide.is_running(now, motion) {
        window.request_animation_frame();
    }
    glide.value(now, motion)
}

fn set(
    hover: &Entity<Pose>,
    pose: Pose,
    cx: &mut App,
) {
    hover.update(cx, |state, cx| {
        *state = pose;
        cx.notify();
    });
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{
        InteractiveElement, Modifiers, ParentElement, Styled, TestAppContext, div, point, px,
    };

    use super::*;
    use crate::test_support::mount;

    #[gpui::test]
    fn the_row_remembers_the_pointer_coming_and_going(cx: &mut TestAppContext) {
        let seen = std::rc::Rc::new(std::cell::Cell::new(Pose::Off));
        let sink = std::rc::Rc::clone(&seen);
        let cx = mount(cx, move |window, cx| {
            let id = ElementId::from("row");
            let hover = row_hover(&id, window, cx);
            sink.set(*hover.read(cx));
            let shell = div().id(id).h(px(36.0)).child("row");
            hovered_by(shell, &hover)
        });
        cx.simulate_mouse_move(point(px(20.0), px(10.0)), None, Modifiers::none());
        cx.run_until_parked();
        let over = seen.get();
        cx.simulate_mouse_move(point(px(20.0), px(300.0)), None, Modifiers::none());
        cx.run_until_parked();
        assert_eq!((over, seen.get()), (Pose::On, Pose::Off));
    }

    #[gpui::test]
    fn the_wash_fades_in_over_100ms(cx: &mut TestAppContext) {
        let seen = std::rc::Rc::new(std::cell::Cell::new(0.0));
        let sink = std::rc::Rc::clone(&seen);
        let cx = mount(cx, move |window, cx| {
            let id = ElementId::from("row");
            let hover = row_hover(&id, window, cx);
            sink.set(wash_share(&hover, window, cx));
            hovered_by(div().id(id).h(px(36.0)).child("row"), &hover)
        });
        cx.simulate_mouse_move(point(px(20.0), px(10.0)), None, Modifiers::none());
        cx.run_until_parked();
        let mut after = |millis: u64| {
            cx.executor().advance_clock(Duration::from_millis(millis));
            cx.update(|window, _| window.refresh());
            cx.run_until_parked();
            seen.get()
        };
        let started = after(0);
        let halfway = after(50);
        let arrived = after(50);
        assert_eq!((started, arrived), (0.0, 1.0));
        assert!(halfway > 0.0 && halfway < 1.0, "{halfway}");
    }
}

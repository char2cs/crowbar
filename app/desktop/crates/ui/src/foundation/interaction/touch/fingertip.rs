use std::time::Duration;

use gpui::{
    App, DispatchPhase, Global, IntoElement, MouseUpEvent, Pixels, Point, ScrollEvent, Styled as _,
    Task, TouchDragEvent, TouchPhase, Window, canvas,
};

const RESTS_AFTER: Duration = Duration::from_millis(100);

#[derive(Default)]
pub struct Fingertip {
    rested: Option<Point<Pixels>>,
    _resting: Option<Task<()>>,
}

impl Global for Fingertip {}

impl std::fmt::Debug for Fingertip {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("Fingertip")
            .field("rested", &self.rested)
            .finish_non_exhaustive()
    }
}

impl Fingertip {
    pub fn feel() -> impl IntoElement {
        canvas(
            |_, _, _| {},
            |_, (), window, _| {
                window.on_mouse_event(touched);
                window.on_mouse_event(released);
                window.on_mouse_event(scrolled);
            },
        )
        .absolute()
        .size_0()
    }

    pub fn lift(cx: &mut App) {
        let Some(finger) = cx.try_global::<Self>() else {
            return;
        };
        let was_shown = finger.rested.is_some();
        cx.set_global(Self::default());
        if was_shown {
            cx.refresh_windows();
        }
    }

    pub(crate) fn rests_at(cx: &App) -> Option<Point<Pixels>> {
        cx.try_global::<Self>()?.rested
    }

    fn land(
        at: Point<Pixels>,
        cx: &mut App,
    ) {
        Self::lift(cx);
        let resting = cx.spawn(async move |cx| {
            cx.background_executor().timer(RESTS_AFTER).await;
            cx.update(|cx| Self::rest(at, cx));
        });
        cx.set_global(Self {
            rested: None,
            _resting: Some(resting),
        });
    }

    fn rest(
        at: Point<Pixels>,
        cx: &mut App,
    ) {
        cx.global_mut::<Self>().rested = Some(at);
        cx.refresh_windows();
    }
}

fn touched(
    event: &TouchDragEvent,
    phase: DispatchPhase,
    _: &mut Window,
    cx: &mut App,
) {
    if phase == DispatchPhase::Capture && event.phase == TouchPhase::Started {
        Fingertip::land(event.start_position, cx);
    }
}

fn released(
    _: &MouseUpEvent,
    phase: DispatchPhase,
    _: &mut Window,
    cx: &mut App,
) {
    if phase == DispatchPhase::Capture {
        Fingertip::lift(cx);
    }
}

fn scrolled(
    _: &ScrollEvent,
    phase: DispatchPhase,
    _: &mut Window,
    cx: &mut App,
) {
    if phase == DispatchPhase::Capture {
        Fingertip::lift(cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        ParentElement as _, TestAppContext, TouchEvent, TouchId, VisualTestContext, div, point, px,
    };

    use super::*;
    use crate::testing::test_support::probe::open;

    fn touch(
        cx: &mut VisualTestContext,
        phase: TouchPhase,
        y: f32,
    ) {
        cx.simulate_event(TouchEvent {
            id: TouchId(1),
            phase,
            position: point(px(10.0), px(y)),
            predicted_position: None,
            force: None,
        });
        cx.run_until_parked();
    }

    fn rests(cx: &mut VisualTestContext) -> bool {
        cx.update(|_, cx| Fingertip::rests_at(cx).is_some())
    }

    fn wait(
        cx: &mut VisualTestContext,
        time: Duration,
    ) {
        cx.executor().advance_clock(time);
        cx.run_until_parked();
    }

    #[gpui::test]
    fn a_finger_presses_after_it_rested_and_never_while_it_scrolls(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| div().child(Fingertip::feel()));
        touch(cx, TouchPhase::Started, 10.0);
        assert!(!rests(cx), "it has only just landed");
        wait(cx, RESTS_AFTER);
        assert!(rests(cx), "it stayed");
        touch(cx, TouchPhase::Ended, 10.0);
        assert!(!rests(cx), "it left");
        touch(cx, TouchPhase::Started, 10.0);
        touch(cx, TouchPhase::Moved, 60.0);
        wait(cx, RESTS_AFTER * 2);
        assert!(!rests(cx), "it scrolls");
        touch(cx, TouchPhase::Ended, 60.0);
    }

    #[gpui::test]
    fn a_finger_that_ios_takes_for_a_slide_presses_nothing(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| div().child(Fingertip::feel()));
        for waited in [Duration::ZERO, RESTS_AFTER] {
            touch(cx, TouchPhase::Started, 10.0);
            wait(cx, waited);
            cx.update(|_, cx| Fingertip::lift(cx));
            touch(cx, TouchPhase::Cancelled, 10.0);
            wait(cx, RESTS_AFTER);
            assert!(!rests(cx), "{waited:?}");
        }
    }
}

use gpui::{
    AnyElement, App, Context, DispatchPhase, IntoElement as _, MouseDownEvent, Pixels,
    PlatformInput, Point, ScrollEvent, Styled as _, TouchDragEvent, TouchEvent, TouchId,
    TouchPhase, Window, canvas,
};
use stage::{Page, Reach};

use crate::phone::shown::phone_view::PhoneView;

const NOBODY: TouchId = TouchId(u64::MAX);

fn stop(
    window: &mut Window,
    cx: &mut App,
) {
    let touch = |phase| TouchEvent {
        id: NOBODY,
        phase,
        ..TouchEvent::default()
    };
    tracing::info!("TOUCHLOG stop in");
    for phase in [TouchPhase::Started, TouchPhase::Cancelled] {
        window.dispatch_event(PlatformInput::Touch(touch(phase)), cx);
    }
    tracing::info!("TOUCHLOG stop out");
}

impl PhoneView {
    pub(crate) fn feel_glides(cx: &Context<'_, Self>) -> AnyElement {
        let view = cx.entity();
        let feel = move |event: &ScrollEvent, phase, window: &mut Window, cx: &mut App| {
            view.update(cx, |view, cx| view.feel((event, phase), window, cx));
        };
        let paint = move |_, (), window: &mut Window, _: &mut App| {
            window.on_mouse_event(feel);
            window.on_mouse_event(dragged);
            window.on_mouse_event(tapped);
        };
        let ground = canvas(|_, _, _| {}, paint);
        ground.absolute().size_0().into_any_element()
    }

    fn feel(
        &self,
        (event, phase): (&ScrollEvent, DispatchPhase),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let is_new = phase == DispatchPhase::Capture;
        if is_new {
            tracing::info!(
                "TOUCHLOG gpui scroll {:?} {:?}",
                event.touch_phase,
                event.delta
            );
        }
        if is_new && !self.glides_on(event, window, cx) {
            window.defer(cx, stop);
        }
    }

    fn glides_on(
        &self,
        event: &ScrollEvent,
        window: &Window,
        cx: &App,
    ) -> bool {
        let moved = event.delta.pixel_delta(window.line_height());
        if moved == Point::default() {
            return true;
        }
        if self.is_covered() {
            return false;
        }
        let across = event.position.x.into();
        let page = self.stage.read(cx).scene(window, cx).page_at(across);
        let (across, along) = match page {
            Some(Page::Threads) => (
                Reach::default(),
                self.threads.read(cx).reach(event.position),
            ),
            Some(Page::Code) => self.work.beside.code.read(cx).reach(event.position, cx),
            Some(Page::Thread) => (Reach::default(), Reach::default()),
            _ => return true,
        };
        if moved.y.abs() >= moved.x.abs() {
            return has_room(along, moved.y);
        }
        has_room(across, moved.x)
    }
}

fn has_room(
    reach: Reach,
    moved: Pixels,
) -> bool {
    if moved > Pixels::ZERO {
        return reach.before > 0.0;
    }
    reach.after > 0.0
}

fn dragged(
    event: &TouchDragEvent,
    phase: DispatchPhase,
    _: &mut Window,
    _: &mut App,
) {
    if phase == DispatchPhase::Capture {
        tracing::info!("TOUCHLOG gpui drag {:?} {:?}", event.phase, event.position);
    }
}

fn tapped(
    event: &MouseDownEvent,
    phase: DispatchPhase,
    _: &mut Window,
    _: &mut App,
) {
    if phase == DispatchPhase::Capture {
        tracing::info!("TOUCHLOG gpui tap {:?}", event.position);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    const PULLS: [(f32, f32); 3] = [(0.0, 90.0), (0.0, -90.0), (90.0, 0.0)];

    #[gpui::test]
    fn a_tap_after_a_pull_that_scrolls_nothing_counts(cx: &mut TestAppContext) {
        for pull in PULLS {
            let mut opened = open(cx, (Route::default(), px(402.0)));
            opened.fling("row inv demo", pull);
            opened.tap("row inv demo");
            assert_eq!(opened.standing().1, 1, "{pull:?} loses the tap");
        }
    }
}

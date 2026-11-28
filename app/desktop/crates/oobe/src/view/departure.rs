use gpui::{Context, TaskExt as _};
use ui::Motion;

use super::View;
use crate::event::Event;
use crate::view::step_motion::{DEPARTURE, StepMotion};

impl View {
    /// Fades first run out, then reports [`Event::Left`].
    pub fn leave(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.leaving() {
            return;
        }
        cx.notify();
        if Motion::of(cx).is_reduced() {
            self.motion = StepMotion::Gone;
            return cx.emit(Event::Left);
        }
        let since = cx.background_executor().now();
        self.motion = StepMotion::Departing { since };
        cx.spawn(async move |this, cx| {
            cx.background_executor().timer(DEPARTURE).await;
            this.update(cx, |_, cx| cx.emit(Event::Left))
        })
        .detach_and_log_err(cx);
    }

    /// Whether [`View::leave`] has been called.
    pub fn leaving(&self) -> bool {
        self.motion.is_departing()
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::time::Duration;

    use gpui::TestAppContext;
    use ui::Motion;

    use super::*;
    use crate::screen::Screen;
    use crate::test_support::FakeCheck;
    use crate::view::tests::{events, open, wait};

    #[gpui::test]
    fn leaving_reports_once_after_the_fade(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open(cx, Screen::PickColors, &check);
        let seen = events(&view, cx);
        view.update(cx, View::leave);
        view.update(cx, View::leave);
        wait(cx, Duration::from_millis(299));
        assert_eq!(seen.borrow().as_slice(), [], "still fading");
        wait(cx, Duration::from_millis(1));
        assert_eq!(seen.borrow().as_slice(), [Event::Left]);
        wait(cx, DEPARTURE);
        assert_eq!(seen.borrow().len(), 1, "once");
    }

    #[gpui::test]
    fn reduced_motion_reports_the_leaving_at_once(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open(cx, Screen::PickColors, &check);
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let seen = events(&view, cx);
        view.update(cx, View::leave);
        cx.run_until_parked();
        assert_eq!(seen.borrow().as_slice(), [Event::Left]);
    }
}

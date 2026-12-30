use std::time::{Duration, Instant};

use gpui::{Context, Window};
use sheet::Request;

use crate::event::Event;
use crate::journey::clock::Clock;
use crate::journey::step::Step;
use crate::layout::Layout;
use crate::parts::start::Start;
use crate::view::View;
use crate::view::ending::Ending;

const ENTRANCE: Duration = Duration::from_millis(3300);

impl View {
    pub(in crate::view) fn clock(cx: &Context<'_, Self>) -> Clock {
        let now = cx.background_executor().now();
        if ui::Motion::of(cx).is_reduced() {
            return (now, stage::Motion::Reduced);
        }
        (now, stage::Motion::Full)
    }

    pub(in crate::view) fn keep_time(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Instant {
        let clock = Self::clock(cx);
        let (now, _) = clock;
        if self.born.is_none() {
            self.born = Some(now);
            self.come_in(clock, cx);
        }
        self.journey.settle(now);
        self.follow_camera(now, self.layout(window, now, cx), cx);
        self.follow_typing(window, cx);
        self.end_when_still(now, cx);
        if self.is_moving(now, cx) {
            window.request_animation_frame();
        }
        now
    }

    fn come_in(
        &mut self,
        (now, motion): Clock,
        cx: &mut Context<'_, Self>,
    ) {
        if let Start::Link { link } = &self.parts.start {
            return self.ask_about(link.clone(), cx);
        }
        self.journey.open.go(1.0, now, motion);
    }

    pub(in crate::view) fn layout(
        &self,
        window: &Window,
        now: Instant,
        cx: &Context<'_, Self>,
    ) -> Layout {
        let keyboard = self.keyboard.value(now, ui::Motion::of(cx));
        Layout::of(window.viewport_size(), keyboard)
    }

    pub(in crate::view) fn entrance(
        &self,
        now: Instant,
        cx: &Context<'_, Self>,
    ) -> Option<Duration> {
        let is_first = matches!(self.parts.start, Start::First);
        if !is_first || ui::Motion::of(cx).is_reduced() {
            return None;
        }
        let elapsed = now.saturating_duration_since(self.born?);
        (elapsed < ENTRANCE).then_some(elapsed)
    }

    fn is_moving(
        &self,
        now: Instant,
        cx: &Context<'_, Self>,
    ) -> bool {
        let is_sliding = self.journey.is_moving(now) || self.picked.is_moving(now);
        let is_making_room = self.keyboard.is_running(now, ui::Motion::of(cx));
        is_sliding || is_making_room || self.entrance(now, cx).is_some()
    }

    fn follow_typing(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let step = self.journey.step();
        let field = match step {
            Step::Address => Some(self.address.clone()),
            Step::Code => Some(self.code.clone()),
            _ => None,
        };
        let field = field.filter(|_| self.ending == Ending::Open);
        let typing = field.as_ref().map(|_| step);
        if typing == self.typing {
            return;
        }
        self.typing = typing;
        let Some(field) = field else {
            window.blur(cx);
            return cx.emit(Event::Show(Request::HideKeyboard));
        };
        field.update(cx, |field, cx| field.focus(window, cx));
    }

    fn end_when_still(
        &mut self,
        now: Instant,
        cx: &mut Context<'_, Self>,
    ) {
        let is_ending = matches!(self.ending, Ending::Leaving | Ending::Landing);
        if is_ending && !self.journey.is_moving(now) {
            self.ending = Ending::Over;
            cx.emit(Event::Closed);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::view::test_support::opened::Opened;

    #[gpui::test]
    fn the_keyboard_comes_and_goes_with_the_page_that_types(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        opened.write("studio");
        assert_eq!(opened.value_of("address"), "studio");
        opened.press("back");
        opened.settle();
        assert!(opened.requests().contains(&Request::HideKeyboard));
        opened.press("type");
        opened.settle();
        assert_eq!(
            opened.value_of("address"),
            "studio",
            "what was typed is kept"
        );
    }

    #[gpui::test]
    fn with_less_motion_every_page_is_there_at_once(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.reduce_motion();
        opened.press("connect");
        assert_eq!(opened.cameras().len(), 1, "it has not flown");
        opened.press("type");
        assert!(opened.shows("address"));
    }
}

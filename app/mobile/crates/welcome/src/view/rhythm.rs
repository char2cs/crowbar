use std::time::{Duration, Instant};

use gpui::{App, Context, FontWeight, Window, font};
use platform::KeyboardKind;
use sheet::Request;
use ui::Theme;

use crate::event::Event;
use crate::journey::clock::Clock;
use crate::journey::step::Step;
use crate::layout::Layout;
use crate::parts::start::Start;
use crate::view::View;
use crate::view::ending::Ending;
use crate::view::paint::lens::CONNECT;
use crate::view::paint::part::fitting::Fitting;
use crate::view::paint::part::wide_button::growth;

const OPEN: f32 = 1.0;
const FIELD: usize = 1;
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
        if self.keyboard.is_running(now, ui::Motion::of(cx)) {
            self.show_the_field();
        }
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
        cx: &App,
    ) -> Layout {
        let keyboard = self.keyboard.value(now, ui::Motion::of(cx));
        let safe = (self.parts.safe_area)(window);
        let layout = Layout::of((window.viewport_size(), safe), keyboard);
        let theme = Theme::of(window, cx);
        let fitting = Fitting::of(window, theme.ui_scale());
        let room = layout.lens(Step::Welcome).frame.width;
        let font = gpui::Font {
            weight: FontWeight::SEMIBOLD,
            ..font(theme.ui_family())
        };
        Layout {
            scale: fitting.scale,
            start_grows: growth(CONNECT, &font, room, &fitting),
            ..layout
        }
    }

    pub(in crate::view) fn entrance(
        &self,
        now: Instant,
        cx: &App,
    ) -> Option<Duration> {
        let is_first = matches!(self.parts.start, Start::First);
        if !is_first || ui::Motion::of(cx).is_reduced() {
            return None;
        }
        let elapsed = now.saturating_duration_since(self.born?);
        (elapsed < ENTRANCE).then_some(elapsed)
    }

    #[must_use]
    pub fn is_busy(
        &self,
        cx: &App,
    ) -> bool {
        let awaits_spaces = self.connected.is_some() && self.arrived(cx).is_none();
        let is_moving = self.is_moving(cx.background_executor().now(), cx);
        is_moving || awaits_spaces || self.meeting.is_busy()
    }

    #[must_use]
    pub fn step(&self) -> Step {
        self.journey.step()
    }

    #[must_use]
    pub fn lets_through(
        &self,
        cx: &App,
    ) -> bool {
        let pose = self.journey.pose(cx.background_executor().now());
        self.ending != Ending::Open || pose.open < OPEN
    }

    fn is_moving(
        &self,
        now: Instant,
        cx: &App,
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
        let typed = match step {
            Step::Address => Some((self.address.clone(), KeyboardKind::Address)),
            Step::Code => Some((self.code.clone(), KeyboardKind::Digits)),
            _ => None,
        };
        let typed = typed.filter(|_| self.ending == Ending::Open);
        let typing = typed.as_ref().map(|_| step);
        if typing == self.typing {
            return;
        }
        self.typing = typing;
        let Some((field, kind)) = typed else {
            window.blur(cx);
            cx.emit(Event::Show(Request::HideKeyboard));
            return cx.emit(Event::Keyboard(KeyboardKind::Plain));
        };
        cx.emit(Event::Keyboard(kind));
        self.show_the_field();
        field.update(cx, |field, cx| field.focus(window, cx));
    }

    pub(in crate::view) fn show_the_field(&self) {
        self.typed.scroll_to_top_of_item(FIELD);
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
    use sheet::Frame;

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
    fn each_field_asks_for_its_keyboard_and_its_page_gives_it_back(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        for (step, kind) in [
            (Step::Address, Some(KeyboardKind::Address)),
            (Step::Print, Some(KeyboardKind::Plain)),
            (Step::Code, Some(KeyboardKind::Digits)),
            (Step::Address, Some(KeyboardKind::Address)),
            (Step::Code, Some(KeyboardKind::Digits)),
            (Step::Print, Some(KeyboardKind::Plain)),
            (Step::Scan, None),
        ] {
            let before = opened.keyboards().len();
            opened.change(|view, cx| view.go_to(step, cx));
            opened.settle();
            assert_eq!(opened.keyboards().get(before).copied(), kind, "{step:?}");
        }
        let given_back = |event: &Event| *event == Event::Keyboard(KeyboardKind::Plain);
        let told = opened.events();
        let at = told.iter().position(given_back).unwrap();
        assert_eq!(told[at - 1], Event::Show(Request::HideKeyboard));
    }

    #[gpui::test]
    fn what_lies_below_shows_only_while_the_pages_come_and_go(cx: &mut TestAppContext) {
        let from = Frame {
            x: 31.0,
            y: 700.0,
            width: 26.0,
            height: 26.0,
        };
        let mut opened = Opened::with(Start::Add { from }, cx);
        let told = |opened: &mut Opened<'_>| {
            let view = opened.view.clone();
            let told = |view: &View, cx: &App| (view.lets_through(cx), view.is_busy(cx));
            view.read_with(opened.cx, told)
        };
        assert_eq!(told(&mut opened), (true, true));
        opened.settle();
        assert_eq!(told(&mut opened), (false, false));
        opened.press("back");
        assert_eq!(told(&mut opened), (true, true));
        opened.settle();
        assert_eq!(opened.events().last(), Some(&Event::Closed));
        assert_eq!(told(&mut opened), (true, false));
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

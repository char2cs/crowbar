use gpui::{Context, Window};
use sheet::{Answer, Phase, Point};

use crate::event::Event;
use crate::journey::step::Step;
use crate::view::View;
use crate::view::act::decision::Decision;
use crate::view::act::spaces::way;
use crate::view::act::swipe::Swipe;
use crate::view::ending::Ending;

const THROW: f32 = 0.18;

impl View {
    pub fn answer(
        &mut self,
        answer: &Answer,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        match answer {
            Answer::ReadCode { text } => self.read(text, cx),
            Answer::CameraRefused => self.go_without_camera(cx),
            Answer::PressButton { alert, button, .. } => {
                self.decide((alert, Decision::of(button)), cx);
            },
            Answer::Leave => self.filming.leave(),
            Answer::Return => self.come_back(cx),
            Answer::Keyboard { height, .. } => self.make_room(*height, cx),
            Answer::Slide { .. } => self.slide(Swipe::of(answer), window, cx),
            _ => return,
        }
        cx.notify();
    }

    #[must_use]
    pub fn takes_slide(
        &self,
        movement: Point,
    ) -> bool {
        if self.ending != Ending::Open {
            return false;
        }
        match self.journey.step() {
            _ if movement.y.abs() > movement.x.abs() => false,
            Step::Spaces => true,
            _ => movement.x > 0.0 && self.can_go_back(),
        }
    }

    fn make_room(
        &mut self,
        height: f32,
        cx: &Context<'_, Self>,
    ) {
        let (now, _) = Self::clock(cx);
        self.keyboard.go_to(height, now, ui::Motion::of(cx));
        self.show_the_field();
    }

    fn slide(
        &mut self,
        swipe: Option<Swipe>,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(swipe) = &swipe else {
            return;
        };
        let clock = Self::clock(cx);
        let layout = self.layout(window, clock.0, cx);
        if self.journey.step() == Step::Spaces {
            return self.swipe_spaces(swipe, way(layout), cx);
        }
        if self.journey.is_at_start() {
            return self.pull_away(swipe, layout.width, cx);
        }
        match swipe.phase {
            Phase::Began => self.journey.hold(layout.width, clock.0),
            Phase::Moved => self.journey.follow(swipe.travelled.x),
            Phase::Ended => self.turn_back(swipe.speed.x, cx),
            Phase::Cancelled => self.turn_back(0.0, cx),
        }
    }

    fn pull_away(
        &mut self,
        swipe: &Swipe,
        width: f32,
        cx: &mut Context<'_, Self>,
    ) {
        let reached = swipe.speed.x.mul_add(THROW, swipe.travelled.x);
        if swipe.phase == Phase::Ended && reached > width / 2.0 {
            self.go_back(cx);
        }
    }

    fn turn_back(
        &mut self,
        speed: f32,
        cx: &mut Context<'_, Self>,
    ) {
        let before = self.journey.step();
        self.journey.release(speed, Self::clock(cx));
        if self.journey.step() != before {
            self.forget_what_was_ahead(cx);
        }
    }

    pub(in crate::view) fn show(
        request: sheet::Request,
        cx: &mut Context<'_, Self>,
    ) {
        cx.emit(Event::Show(request));
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Frame;

    use super::*;
    use crate::parts::start::Start;
    use crate::view::test_support::opened::Opened;

    const PLUS: Frame = Frame {
        x: 31.0,
        y: 700.0,
        width: 26.0,
        height: 26.0,
    };

    #[gpui::test]
    fn a_page_is_pulled_back_only_when_it_is_let_go_far_enough(cx: &mut TestAppContext) {
        const CASES: [(Phase, f32, &str); 3] = [
            (Phase::Ended, 60.0, "address"),
            (Phase::Cancelled, 100.0, "address"),
            (Phase::Ended, 300.0, "camera"),
        ];
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        for (end, along, wanted) in CASES {
            opened.drag(end, along);
            assert!(opened.shows(wanted), "{end:?} at {along}");
        }
    }

    #[gpui::test]
    fn the_first_page_of_adding_is_pulled_away(cx: &mut TestAppContext) {
        let mut opened = Opened::with(Start::Add { from: PLUS }, cx);
        opened.settle();
        opened.drag(Phase::Ended, 60.0);
        assert!(!opened.events().contains(&Event::Closed));
        opened.drag(Phase::Ended, 300.0);
        assert!(opened.events().contains(&Event::Closed));
    }

    #[gpui::test]
    fn only_a_way_back_takes_a_slide(cx: &mut TestAppContext) {
        type Case = (Step, (f32, f32), bool);
        const CASES: [Case; 5] = [
            (Step::Welcome, (10.0, 0.0), false),
            (Step::Scan, (10.0, 0.0), true),
            (Step::Scan, (-10.0, 0.0), false),
            (Step::Address, (10.0, 1.0), true),
            (Step::Address, (1.0, 10.0), false),
        ];
        let mut opened = Opened::first(cx);
        for (step, (x, y), wanted) in CASES {
            opened.stand_at(step);
            let takes = |view: &View, _: &gpui::App| view.takes_slide(Point { x, y });
            let takes = opened.view.read_with(opened.cx, takes);
            assert_eq!(takes, wanted, "{step:?} {x} {y}");
        }
    }
}

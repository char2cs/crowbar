pub(crate) mod decision;
pub(crate) mod joining;
pub(crate) mod question;
pub(crate) mod scanning;
pub(crate) mod spaces;
pub(crate) mod swipe;
pub(crate) mod typing;

use gpui::Context;

use crate::journey::step::Step;
use crate::parts::start::Start;
use crate::view::View;
use crate::view::ending::Ending;

const SHUT: f32 = 0.0;

impl View {
    pub(in crate::view) fn can_cancel(&self) -> bool {
        !matches!(self.parts.start, Start::First)
    }

    pub(in crate::view) fn can_go_back(&self) -> bool {
        let is_open = self.ending == Ending::Open && self.journey.step() != Step::Spaces;
        is_open && (self.can_cancel() || !self.journey.is_at_start())
    }

    pub(in crate::view) fn go_back(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.can_go_back() {
            return;
        }
        if self.journey.is_at_start() {
            return self.cancel(cx);
        }
        self.journey.go_back(Self::clock(cx));
        self.forget_what_was_ahead(cx);
        cx.notify();
    }

    pub(in crate::view) fn cancel(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = Self::clock(cx);
        self.meeting.part();
        self.journey.open.go(SHUT, now, motion);
        self.ending = Ending::Leaving;
        cx.notify();
    }

    pub(in crate::view) fn forget_what_was_ahead(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = Self::clock(cx);
        if self.meeting.is_busy() {
            self.clear_code(cx);
        }
        match self.journey.step() {
            Step::Print | Step::Code => self.meeting.calm_down(),
            _ => self.meeting.part(),
        }
        self.journey.lock.go(SHUT, now, motion);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::{Answer, Frame};

    use crate::event::Event;
    use crate::parts::start::Start;
    use crate::view::test_support::opened::{LINK, Opened};

    const PLUS: Frame = Frame {
        x: 31.0,
        y: 700.0,
        width: 26.0,
        height: 26.0,
    };

    #[gpui::test]
    fn adding_is_cancelled_at_its_first_page_and_leaves_nothing_behind(cx: &mut TestAppContext) {
        let mut opened = Opened::with(Start::Add { from: PLUS }, cx);
        opened.settle();
        assert_eq!(opened.label_of("back"), "Cancel");
        opened.press("back");
        assert_ne!(
            opened.events().last(),
            Some(&Event::Closed),
            "it still goes"
        );
        opened.settle();
        assert_eq!(opened.events().last(), Some(&Event::Closed));
        assert_eq!(opened.elements(), []);
    }

    #[gpui::test]
    fn cancelling_stops_what_is_under_way(cx: &mut TestAppContext) {
        let mut opened = Opened::with(Start::Add { from: PLUS }, cx);
        opened.settle();
        opened.answer(&Answer::ReadCode {
            text: LINK.to_owned(),
        });
        assert!(opened.is_connecting());
        opened.press("back");
        assert!(!opened.is_connecting());
    }

    #[gpui::test]
    fn every_step_of_adding_goes_back_to_the_one_before(cx: &mut TestAppContext) {
        let mut opened = Opened::with(Start::Add { from: PLUS }, cx);
        opened.settle();
        opened.press("type");
        opened.settle();
        assert_eq!(opened.label_of("back"), "Back");
        opened.press("back");
        opened.settle();
        assert_eq!(opened.label_of("back"), "Cancel");
        assert!(!opened.events().contains(&Event::Closed));
    }

    #[gpui::test]
    fn the_first_launch_has_nothing_to_go_back_to(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.settle();
        assert!(!opened.shows("back"));
    }
}

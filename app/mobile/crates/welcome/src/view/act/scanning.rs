use gpui::Context;
use transport::PairingLink;

use crate::journey::step::Step;
use crate::meeting::computer::Computer;
use crate::meeting::introduction::Introduction;
use crate::view::View;
use crate::view::ending::Ending;

const FOUND: f32 = 1.0;

impl View {
    pub(in crate::view) fn go_to(
        &mut self,
        step: Step,
        cx: &mut Context<'_, Self>,
    ) {
        self.journey.go_to(step, Self::clock(cx));
        cx.notify();
    }

    pub(in crate::view) fn scan(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.go_to(Step::Scan, cx);
        self.forget_what_was_ahead(cx);
        self.connected = None;
        self.meeting.spent = None;
    }

    pub(in crate::view) fn type_address(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.go_to(Step::Address, cx);
        self.meeting.part();
    }

    pub(in crate::view) fn read(
        &mut self,
        text: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let is_looking = self.journey.step() == Step::Scan && self.ending == Ending::Open;
        let is_known = self.meeting.spent.as_deref() == Some(text);
        let is_new = is_looking && !is_known && !self.meeting.is_busy();
        if !is_new {
            return;
        }
        let Ok(link) = PairingLink::parse(text) else {
            return;
        };
        self.meeting.spent = Some(text.to_owned());
        self.meet(link, cx);
    }

    pub(in crate::view) fn meet(
        &mut self,
        link: PairingLink,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = Self::clock(cx);
        self.journey.lock.go(FOUND, now, motion);
        let introduction = Introduction::Link(Box::new(link));
        self.meeting.computer = Some(Computer::known_by(introduction));
        self.join(cx);
    }

    pub(in crate::view) fn go_without_camera(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.filming.refuse();
        let is_waiting = self.journey.step() == Step::Scan && self.meeting.computer.is_none();
        if is_waiting && self.ending == Ending::Open {
            self.type_address(cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::{Answer, Request};

    use crate::journey::step::Step;
    use crate::view::test_support::opened::Opened;

    #[gpui::test]
    fn a_code_that_is_not_crowbars_changes_nothing(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        let before = (opened.elements(), opened.cameras());
        for text in ["https://example.com", "crowbar://pair?a=x", ""] {
            opened.answer(&Answer::ReadCode { text: text.into() });
            opened.settle();
        }
        assert_eq!((opened.elements(), opened.cameras()), before);
    }

    #[gpui::test]
    fn without_the_camera_one_types_and_is_told_where_to_allow_it(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        opened.answer(&Answer::CameraRefused);
        opened.settle();
        assert!(opened.shows("address"));
        let note = "The camera is off. Allow it for Crowbar in iOS Settings, or type the address.";
        assert_eq!(opened.label_of("note"), note);
        assert_eq!(opened.cameras().last(), Some(&Request::CloseCamera));
        opened.press("back");
        opened.settle();
        assert_eq!(opened.label_of("title"), "The camera is off");
        assert_eq!(opened.cameras().last(), Some(&Request::CloseCamera));
    }
}

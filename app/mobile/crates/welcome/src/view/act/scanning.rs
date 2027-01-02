use gpui::Context;
use sheet::Request;
use transport::PairingLink;

use crate::journey::step::Step;
use crate::meeting::computer::Computer;
use crate::meeting::introduction::Introduction;
use crate::meeting::trouble::Trouble;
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
        self.meet(Introduction::Scanned(Box::new(link)), cx);
    }

    pub(in crate::view) fn meet(
        &mut self,
        introduction: Introduction,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = Self::clock(cx);
        self.journey.lock.go(FOUND, now, motion);
        self.meeting.computer = Some(Computer::known_by(introduction));
        self.join(cx);
    }

    pub(in crate::view) fn go_without_camera(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let is_known = self.filming.was_asked_again();
        self.filming.refuse();
        let is_unmet = self.meeting.computer.is_none() && self.meeting.trouble.is_none();
        let is_waiting = self.journey.step() == Step::Scan && is_unmet;
        let goes_on = is_waiting && !is_known && self.ending == Ending::Open;
        if goes_on {
            self.type_address(cx);
        }
    }

    pub(in crate::view) fn open_settings(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        Self::show(Request::OpenIosSettings, cx);
        if self.meeting.trouble != Some(Trouble::NoLocalNetwork) {
            self.scan(cx);
        }
    }

    pub(in crate::view) fn come_back(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.filming.come_back();
        let is_shut_out = self.meeting.trouble == Some(Trouble::NoLocalNetwork);
        if is_shut_out && self.ending == Ending::Open {
            self.try_again(cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Answer;

    use super::*;
    use crate::view::test_support::opened::{LINK, Opened};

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

    #[gpui::test]
    fn the_same_code_counts_again_after_the_way_back_to_the_camera(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        let code = Answer::ReadCode { text: LINK.into() };
        opened.answer(&code);
        opened.change(|view, _| view.meeting.fail(Trouble::Silent));
        opened.answer(&code);
        assert!(!opened.is_connecting(), "the camera still sees it");
        opened.press("type");
        opened.settle();
        opened.press("back");
        opened.settle();
        opened.answer(&code);
        assert!(opened.is_connecting());
    }

    fn refused(cx: &mut TestAppContext) -> Opened<'_> {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Scan);
        opened.answer(&Answer::CameraRefused);
        opened.settle();
        opened
    }

    fn come_from_settings(opened: &mut Opened<'_>) {
        opened.press("settings");
        assert!(opened.requests().contains(&Request::OpenIosSettings));
        opened.answer(&Answer::Leave);
        opened.settle();
        opened.answer(&Answer::Return);
        opened.settle();
    }

    #[gpui::test]
    fn whoever_comes_from_the_settings_is_back_at_scanning(cx: &mut TestAppContext) {
        let mut opened = refused(cx);
        assert_eq!(opened.label_of("settings"), "Open Settings");
        for page in ["address", "camera"] {
            assert!(opened.shows(page), "{page}");
            come_from_settings(&mut opened);
            let last = opened.cameras().pop();
            assert!(matches!(last, Some(Request::Camera { .. })), "{last:?}");
            assert_eq!(opened.label_of("title"), "Scan the code");
            assert!(!opened.shows("settings"));
            opened.answer(&Answer::CameraRefused);
            opened.settle();
            assert_eq!(opened.label_of("title"), "The camera is off");
            assert_eq!(opened.cameras().last(), Some(&Request::CloseCamera));
        }
    }

    #[gpui::test]
    fn whoever_looks_elsewhere_meanwhile_stays_at_typing(cx: &mut TestAppContext) {
        let mut opened = refused(cx);
        opened.answer(&Answer::Leave);
        opened.answer(&Answer::Return);
        opened.settle();
        assert!(opened.shows("address") && opened.shows("settings"));
        opened.press("back");
        opened.settle();
        assert_eq!(opened.label_of("title"), "Scan the code");
    }
}

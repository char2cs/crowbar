pub(crate) mod address;
pub(crate) mod code;
pub(crate) mod place;
pub(crate) mod print;
pub(crate) mod scan;
pub(crate) mod spaces;
pub(crate) mod welcome;

use gpui::{AnyElement, Context, Div, Stateful, StatefulInteractiveElement as _};

use crate::journey::step::Step;
use crate::meeting::trouble::Trouble;
use crate::view::View;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::page::scan::CAMERA_OFF;
use crate::view::paint::part::weight::Weight;
use crate::view::paint::part::wide_button::{WideButton, beside};

impl View {
    pub(in crate::view) fn page(
        &self,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        match drawing.scene.step {
            Step::Welcome => drawing.laid(vec![welcome::welcome(drawing)], None),
            Step::Scan => self.scan_page(drawing, cx),
            Step::Address => self.address_page(drawing, cx),
            Step::Print => self.print_page(drawing, cx),
            Step::Code => self.code_page(drawing, cx),
            Step::Spaces => self.spaces_page(drawing, cx),
        }
    }

    pub(super) fn said(
        &self,
        usual: &str,
        drawing: &Drawing<'_>,
    ) -> Div {
        let trouble = self.meeting.trouble.filter(|_| drawing.scene.is_current);
        match trouble {
            Some(trouble) => drawing.warning(&trouble.sentence(&self.meeting.name())),
            None => drawing.words(usual),
        }
    }

    pub(super) fn can_retry(&self) -> bool {
        let trouble = self.meeting.trouble;
        let is_worth_it = trouble.is_some_and(Trouble::is_worth_another_try);
        is_worth_it && self.meeting.computer.is_some()
    }

    pub(super) fn is_without_camera(&self) -> bool {
        self.filming.is_refused() && self.meeting.trouble.is_none()
    }

    pub(super) fn camera_words(&self) -> Option<&'static str> {
        let is_told_below = self.meeting.trouble.is_none() && self.meeting.computer.is_none();
        (self.filming.is_refused() && !is_told_below).then_some(CAMERA_OFF)
    }

    pub(super) fn beside_settings(
        &self,
        button: Stateful<Div>,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let is_shut_out = self.meeting.trouble == Some(Trouble::NoLocalNetwork);
        let settings = (is_shut_out || self.is_without_camera())
            .then(|| Self::settings(drawing, Weight::Quiet, cx));
        beside(settings.into_iter().chain([button]), drawing.look)
    }

    pub(super) fn settings(
        drawing: &Drawing<'_>,
        weight: Weight,
        cx: &mut Context<'_, Self>,
    ) -> Stateful<Div> {
        let settings = WideButton::new("settings", "Open Settings", weight);
        let press = cx.listener(|view, _, _, cx| view.open_settings(cx));
        drawing.button(settings).on_click(press)
    }

    pub(super) fn again(
        &self,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Option<Div> {
        self.can_retry().then(|| {
            let again = WideButton::new("again", "Try again", Weight::Main);
            let press = cx.listener(|view, _, _, cx| view.try_again(cx));
            let again = drawing.button(again).on_click(press);
            self.beside_settings(again, drawing, cx)
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::view::test_support::opened::Opened;

    #[gpui::test]
    fn trouble_is_said_where_the_hint_was(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        let hint = opened.label_of("note");
        for (trouble, is_hint) in [(Some(Trouble::Silent), false), (None, true)] {
            opened.change(|view, _| view.meeting.trouble = trouble);
            assert_eq!(opened.label_of("note") == hint, is_hint, "{trouble:?}");
            assert_eq!(
                opened.label_of("continue"),
                "Continue",
                "nobody is known yet"
            );
        }
    }
}

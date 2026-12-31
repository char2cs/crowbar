pub(crate) mod address;
pub(crate) mod code;
pub(crate) mod place;
pub(crate) mod print;
pub(crate) mod scan;
pub(crate) mod spaces;
pub(crate) mod welcome;

use gpui::{AnyElement, Context, Div};

use crate::journey::step::Step;
use crate::meeting::trouble::Trouble;
use crate::view::View;
use crate::view::paint::drawing::Drawing;

impl View {
    pub(in crate::view) fn page(
        &self,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        match drawing.scene.step {
            Step::Welcome => vec![welcome::welcome(drawing)],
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

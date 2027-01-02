use gpui::{Div, Font, InteractiveElement, ParentElement, Styled, div};
use ui::pieces;

use crate::look::Look;

const SLACK: f32 = 1.0;
const SMALLEST: f32 = 0.75;

pub(crate) struct Label<'a> {
    text: &'a str,
    font: Font,
    letters: (f32, f32),
    least: f32,
}

impl<'a> Label<'a> {
    pub(crate) fn of(
        text: &'a str,
        font: Font,
        letters: (f32, f32),
    ) -> Self {
        Self {
            text,
            font,
            letters,
            least: SMALLEST,
        }
    }

    pub(crate) fn least(
        self,
        least: f32,
    ) -> Self {
        Self { least, ..self }
    }

    pub(crate) fn height(
        &self,
        look: &Look,
        room: f32,
    ) -> f32 {
        if !look.is_huge() {
            return self.letters.1;
        }
        let share = self.share(look, room);
        let (size, line) = (self.letters.0 * share, self.letters.1 * share);
        line * look.lines_of(self.text, self.font.clone(), (size, room))
    }

    pub(crate) fn more(
        &self,
        look: &Look,
        room: f32,
    ) -> f32 {
        self.height(look, room) - self.letters.1
    }

    pub(crate) fn drawn(
        &self,
        look: &Look,
        room: f32,
    ) -> Div {
        let share = self.share(look, room);
        let called = self.text.to_owned();
        let label = div()
            .debug_selector(move || format!("label {called}"))
            .font(self.font.clone())
            .text_size(Look::size(self.letters.0 * share))
            .line_height(look.points(self.letters.1 * share))
            .child(self.text.to_owned());
        if look.is_huge() {
            return label;
        }
        label.truncate()
    }

    fn share(
        &self,
        look: &Look,
        room: f32,
    ) -> f32 {
        if !look.is_huge() {
            return 1.0;
        }
        let widths = pieces(self.text).into_iter();
        let widths =
            widths.map(|piece| look.width(piece.trim_end(), self.font.clone(), self.letters.0));
        let widest = widths.fold(1.0, f32::max) + SLACK;
        (room / widest).clamp(self.least, 1.0)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, font};

    use super::*;
    use crate::test_support::look::look_at;

    const NAME: &str = "the warehouse by the harbour";

    #[gpui::test]
    fn a_label_has_one_line_until_the_text_is_huge(cx: &mut TestAppContext) {
        for (scale, is_higher) in [(1.0, false), (1.4, false), (3.0, true)] {
            let look = look_at(scale, cx);
            let label = Label::of(NAME, font(look.heading), (40.0, 44.0)).least(0.5);
            assert_eq!(label.more(&look, 360.0) > 0.0, is_higher, "{scale}");
        }
    }
}

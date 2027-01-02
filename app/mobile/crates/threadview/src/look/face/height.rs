use crate::look::Look;
use crate::look::face::fit::Fit;
use crate::look::face::fit::below::Below;
use crate::look::face::fit::seat::Seat;
use crate::look::face::fit::seating::Seating;
use crate::look::face::marks::{packed, whole};
use crate::look::face::{DETAIL_LINE, Face, GLYPH, NAME_LINE};

const FINGER: f32 = 44.0;

impl Face<'_> {
    pub(crate) fn height(
        &self,
        look: &Look,
        seat: Seat,
        usual: f32,
    ) -> f32 {
        if !look.is_huge() {
            return usual;
        }
        let fit = self.fit(look, seat);
        let label = self.row.shown_label();
        let size = self.family(look).1 * fit.share;
        let names = look.lines_of(label, self.name_font(look), (size, fit.words));
        let below = self.below(look, seat, &fit).height();
        let words = names.mul_add(NAME_LINE * fit.share, below);
        usual.max(words + usual - NAME_LINE - DETAIL_LINE)
    }

    pub(super) fn below(
        &self,
        look: &Look,
        seat: Seat,
        fit: &Fit,
    ) -> Below {
        let text = self.detail_lines(look, fit.words) * DETAIL_LINE;
        let line = DETAIL_LINE.max(FINGER / look.scale);
        let widths = self.widths_below(look, seat, fit);
        let taken = self.detail_width(look) + whole(&widths);
        Below {
            text,
            line,
            is_shared: taken <= fit.words,
            rows: packed(widths, fit.words),
        }
    }

    fn widths_below(
        &self,
        look: &Look,
        seat: Seat,
        fit: &Fit,
    ) -> Vec<f32> {
        if fit.seating == Seating::Beside {
            return Vec::new();
        }
        let glyph = self.glyph(look).map(|_| look.picture(GLYPH).into());
        let glyph = glyph.filter(|_| fit.seating == Seating::Alone);
        let marks = self.widths(look, seat.end);
        glyph.into_iter().chain(marks).collect()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::Attention;

    use super::*;
    use crate::test_support::look::look_at;
    use crate::test_support::rows::thread;

    const USUAL: f32 = 54.0;

    #[gpui::test]
    fn a_face_takes_the_room_its_lines_need_at_an_accessibility_size(cx: &mut TestAppContext) {
        let short = thread("a", 0, "Sync");
        let mut long = thread("b", 0, "Open the gate of the old lighthouse by the harbour");
        long.attention = Attention::Needed;
        let seat = Seat {
            room: 300.0,
            end: 0.0,
        };
        for (row, scale, least) in [
            (&short, 3.0, USUAL),
            (&long, 1.0, USUAL),
            (&long, 3.0, USUAL + 4.0 * NAME_LINE),
        ] {
            let high = Face::of(row).height(&look_at(scale, cx), seat, USUAL);
            assert!(high >= least, "{scale}: {high}");
            assert_eq!(high > USUAL, least > USUAL, "{scale}: {high}");
        }
    }
}

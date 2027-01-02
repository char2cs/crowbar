use gpui::FontWeight;
use ui::pieces;

use crate::look::Look;
use crate::look::face::fit::seat::Seat;
use crate::look::face::fit::{Fit, SHELL_GAP};
use crate::look::face::{Face, GLYPH};

const SLACK: f32 = 1.0;

impl Face<'_> {
    pub(in crate::look::face) fn fit(
        &self,
        look: &Look,
        seat: Seat,
    ) -> Fit {
        let picture = self.glyph(look).map(|_| look.picture(GLYPH).into());
        let apart = |width: f32| width + SHELL_GAP;
        let marks = self.widths(look, seat.end).into_iter();
        let others = marks.map(apart).sum();
        let word = look.is_huge().then(|| self.longest_word(look) + SLACK);
        Fit::of(
            seat.room,
            (picture.map_or(0.0, apart), others),
            word.unwrap_or(f32::NEG_INFINITY),
        )
    }

    pub(in crate::look::face) fn name_font(
        &self,
        look: &Look,
    ) -> gpui::Font {
        gpui::Font {
            weight: FontWeight::MEDIUM,
            ..gpui::font(self.family(look).0)
        }
    }

    fn longest_word(
        &self,
        look: &Look,
    ) -> f32 {
        let font = self.name_font(look);
        let size = self.family(look).1;
        let label = self.row.shown_label();
        let words = pieces(label).into_iter();
        words
            .map(|word| look.width(word.trim_end(), font.clone(), size))
            .fold(0.0, f32::max)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::look::face::Face;
    use crate::look::face::fit::seat::Seat;
    use crate::look::face::fit::seating::Seating;
    use crate::test_support::look::look_at;
    use crate::test_support::rows::folder;

    #[gpui::test]
    fn a_word_that_has_no_room_beside_the_rest_goes_over_it(cx: &mut TestAppContext) {
        let row = folder("f", 0, "Documentation");
        for (scale, end, seating) in [
            (1.0, 300.0, Seating::Beside),
            (1.7, 0.0, Seating::Beside),
            (1.7, 160.0, Seating::BesideThePicture),
            (3.1, 60.0, Seating::Alone),
        ] {
            let look = look_at(scale, cx);
            let seat = Seat { room: 350.0, end };
            assert_eq!(Face::of(&row).fit(&look, seat).seating, seating, "{scale}");
            assert!(look.points(1.0) > px(0.0));
        }
    }
}

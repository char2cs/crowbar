use sheet::{Face, Frame, GlassButton};
use stage::{Page, Sides};

use crate::page::part::part;

pub(crate) const SIDE: f32 = 44.0;
pub(crate) const EDGE: f32 = 12.0;
pub(crate) const GAP: f32 = 10.0;
const INNER: &str = "inner-";
const LEADING: &str = "leading";
const TRAILING: &str = "trailing";

#[derive(Debug, Clone, Copy)]
pub(crate) struct HeaderPlace {
    pub(crate) column: Option<Page>,
    pub(crate) left: f32,
    pub(crate) right: f32,
    pub(crate) middle: f32,
    pub(crate) sides: Sides,
}

impl HeaderPlace {
    pub(crate) fn leading(
        self,
        face: Face,
    ) -> GlassButton {
        self.button(LEADING, self.leading_frame(), face)
    }

    pub(crate) fn trailing(
        self,
        (nth, face): (usize, Face),
    ) -> GlassButton {
        let name = INNER.repeat(nth) + TRAILING;
        let inner: f32 = (0..nth).map(|_| SIDE + GAP).sum();
        let x = self.right - self.margin() - SIDE - inner;
        self.button(&name, self.frame(x), face)
    }

    pub(crate) fn past_the_margin(self) -> f32 {
        self.sides.right + EDGE - self.margin()
    }

    fn margin(self) -> f32 {
        let amid_what_is_left = (self.right - self.sides.left - SIDE) / 2.0;
        amid_what_is_left.min(self.sides.right + EDGE)
    }

    pub(crate) fn leading_frame(self) -> Frame {
        self.frame(self.left + self.sides.left + EDGE)
    }

    fn frame(
        self,
        x: f32,
    ) -> Frame {
        Frame::square((x, self.middle - SIDE / 2.0), SIDE)
    }

    fn button(
        self,
        name: &str,
        frame: Frame,
        face: Face,
    ) -> GlassButton {
        let of_column = self.column.map(|page| part(name, page).to_string());
        GlassButton {
            spot: of_column.unwrap_or_else(|| name.to_owned()),
            frame,
            face,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use ui::IconName;

    #[test]
    fn the_buttons_stand_at_the_outer_margins_of_their_header() {
        let alone = HeaderPlace {
            column: None,
            left: 88.0,
            right: 490.0,
            middle: 90.0,
            sides: Sides::default(),
        };
        let beside = HeaderPlace {
            column: Some(Page::Code),
            ..alone
        };
        for (place, column) in [(alone, ""), (beside, "-code")] {
            let face = || Face::new(("a", "A"), IconName::X);
            let outer = place.trailing((0, face()));
            let sides = [place.leading(face()), place.trailing((1, face())), outer];
            let found = sides.map(|one| (one.spot, one.frame.x, one.frame.y));
            let want = [
                ("leading", 100.0),
                ("inner-trailing", 380.0),
                ("trailing", 434.0),
            ];
            assert_eq!(
                found,
                want.map(|(spot, x)| (format!("{spot}{column}"), x, 68.0))
            );
        }
    }
    fn placed(
        (left, right): (f32, f32),
        sides: Sides,
    ) -> HeaderPlace {
        HeaderPlace {
            column: None,
            left,
            right,
            middle: 90.0,
            sides,
        }
    }

    #[test]
    fn the_buttons_stand_between_the_sides_and_amid_what_is_left_of_a_page() {
        type Pair = (f32, f32);
        type Case = (Pair, Pair, [f32; 2]);
        const CASES: [Case; 4] = [
            ((0.0, 466.0), (0.0, 84.0), [12.0, 326.0]),
            ((0.0, 874.0), (59.0, 59.0), [71.0, 759.0]),
            ((-416.0, 50.0), (0.0, 84.0), [-404.0, 3.0]),
            ((-591.0, 109.0), (59.0, 59.0), [-520.0, 62.0]),
        ];
        for (page, (left, right), want) in CASES {
            let place = placed(page, Sides { left, right });
            let face = || Face::new(("a", "A"), IconName::X);
            let sides = [place.leading(face()), place.trailing((0, face()))];
            assert_eq!(sides.map(|one| one.frame.x), want, "{page:?}");
        }
    }
}

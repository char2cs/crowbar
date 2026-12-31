use sheet::{Face, Frame, GlassButton};
use stage::Page;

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
        let at_the_margin = self.right - EDGE - SIDE;
        let amid_what_is_left = (self.right - SIDE) / 2.0;
        let x = at_the_margin.max(amid_what_is_left) - inner;
        self.button(&name, self.frame(x), face)
    }

    pub(crate) fn leading_frame(self) -> Frame {
        self.frame(self.left + EDGE)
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

    #[test]
    fn the_buttons_stand_at_the_outer_margins_of_their_header() {
        let alone = HeaderPlace {
            column: None,
            left: 88.0,
            right: 490.0,
            middle: 90.0,
        };
        let beside = HeaderPlace {
            column: Some(Page::Code),
            ..alone
        };
        for (place, column) in [(alone, ""), (beside, "-code")] {
            let face = || Face::new(("a", "A"), "X");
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
}

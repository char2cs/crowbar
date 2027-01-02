use crate::look::Look;
use crate::look::face::Face;
use crate::look::face::fit::seat::Seat;

const MOST: usize = 3;
const ROW: f32 = 52.0;
const EDGE: f32 = 10.0;
const ABOVE: f32 = 14.0;
const BELOW: f32 = 25.0;
const CONTROL: f32 = 50.0;
const CONTROL_MOST: f32 = 23.0 / 17.0;
const SIDE: f32 = 20.0;
const OF_THE_PAGE: f32 = 0.5;

pub(super) struct Closed {
    pub(super) width: f32,
    pub(super) height: f32,
}

impl Closed {
    pub(super) fn shown(
        &self,
        faces: &[Face<'_>],
        look: &Look,
    ) -> usize {
        let seat = Seat {
            room: self.width - 2.0 * (EDGE + SIDE),
            end: 0.0,
        };
        let heights = faces.iter().take(MOST);
        let heights = heights.map(|face| f32::from(look.points(face.height(look, seat, ROW))));
        fitting(&heights.collect::<Vec<_>>(), (faces.len(), self.room(look)))
    }

    fn room(
        &self,
        look: &Look,
    ) -> (f32, f32) {
        let control = CONTROL * look.scale.min(CONTROL_MOST);
        let taken = EDGE + ABOVE + BELOW + control;
        let more = f32::from(look.points(ROW));
        (self.height * OF_THE_PAGE - taken, more)
    }
}

fn fitting(
    heights: &[f32],
    (count, (room, more)): (usize, (f32, f32)),
) -> usize {
    let fits = |shown: &usize| {
        let rows: f32 = heights.iter().take(*shown).sum();
        let overflow = more * f32::from(u8::from(count > *shown));
        rows + overflow <= room
    };
    let most = heights.len();
    (1..=most).rev().find(fits).unwrap_or(most.min(1))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn as_many_rows_as_fit_with_the_row_that_counts_the_rest_and_never_none() {
        let cases = [
            (3, 300.0, 3),
            (4, 300.0, 3),
            (4, 200.0, 2),
            (3, 150.0, 3),
            (4, 10.0, 1),
        ];
        for (count, room, shown) in cases {
            let found = fitting(&[50.0, 50.0, 50.0], (count, (room, 60.0)));
            assert_eq!(found, shown, "{count} in {room}");
        }
        assert_eq!(fitting(&[], (0, (100.0, 60.0))), 0);
    }
}

pub(super) mod below;
mod fitting;
pub(crate) mod seat;
pub(super) mod seating;

use crate::look::face::fit::seating::Seating;

const SMALLEST: f32 = 0.75;
pub(super) const SHELL_GAP: f32 = 12.0;

#[derive(Clone, Copy)]
pub(super) struct Fit {
    pub(super) seating: Seating,
    pub(super) share: f32,
    pub(super) words: f32,
}

impl Fit {
    pub(super) fn of(
        room: f32,
        (picture, others): (f32, f32),
        word: f32,
    ) -> Self {
        let free = room - picture;
        let beside = Self {
            seating: Seating::Beside,
            share: 1.0,
            words: free - others,
        };
        let beside_the_picture = Self {
            seating: Seating::BesideThePicture,
            words: free,
            ..beside
        };
        if word <= beside.words {
            return beside;
        }
        if word <= free {
            return beside_the_picture;
        }
        Self {
            seating: Seating::Alone,
            share: (room / word).clamp(SMALLEST, 1.0),
            words: room,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_long_word_gets_the_room_then_gets_smaller_and_only_then_breaks() {
        let cases = [
            (360.0, Seating::Beside, 1.0),
            (330.0, Seating::BesideThePicture, 1.0),
            (250.0, Seating::Alone, 1.0),
            (200.0, Seating::Alone, 0.8),
            (100.0, Seating::Alone, SMALLEST),
        ];
        for (room, seating, share) in cases {
            let fit = Fit::of(room, (48.0, 60.0), 250.0);
            assert_eq!((fit.seating, fit.share), (seating, share), "{room}");
        }
    }
}

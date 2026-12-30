pub(crate) mod reach;
pub(crate) mod way;

use crate::gesture::touch::reach::Reach;
use crate::gesture::touch::way::Way;

const CLEARLY_FASTER: f32 = 1.2;
const LEFT_EDGE: f32 = 30.0;

#[derive(Debug, Clone, Copy, PartialEq, Default)]
pub struct Touch {
    pub x: f32,
    pub movement: (f32, f32),
    pub across: Reach,
    pub along: Reach,
}

impl Touch {
    pub(crate) fn way(self) -> Option<Way> {
        let (across, along) = self.movement;
        let is_sideways = across.abs() > along.abs() * CLEARLY_FASTER;
        match (is_sideways, across > 0.0, along > 0.0) {
            (true, true, _) => Some(Way::Right),
            (true, false, _) => Some(Way::Left),
            _ if along.abs() <= across.abs() => None,
            (false, _, true) => Some(Way::Down),
            (false, _, false) => Some(Way::Up),
        }
    }

    pub(crate) fn is_at_the_edge(self) -> bool {
        self.x < LEFT_EDGE
    }

    pub(crate) fn scrolls_first(
        self,
        way: Way,
    ) -> bool {
        match way {
            Way::Right => self.across.can_go_back() && !self.is_at_the_edge(),
            Way::Left => self.across.can_go_on(),
            Way::Down => self.along.can_go_back(),
            Way::Up => self.along.can_go_on(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const CODE: Reach = Reach {
        before: 40.0,
        after: 40.0,
    };

    #[test]
    fn a_finger_goes_sideways_only_when_that_is_clearly_faster() {
        type Case = ((f32, f32), Option<Way>);
        const CASES: [Case; 7] = [
            ((10.0, 2.0), Some(Way::Right)),
            ((-10.0, 8.0), Some(Way::Left)),
            ((10.0, 9.0), None),
            ((-10.0, -9.9), None),
            ((9.0, 10.0), Some(Way::Down)),
            ((0.0, -4.0), Some(Way::Up)),
            ((0.0, 0.0), None),
        ];
        for (movement, way) in CASES {
            let still = Touch::default();
            assert_eq!(Touch { movement, ..still }.way(), way, "{movement:?}");
        }
    }

    #[test]
    fn what_can_still_scroll_goes_first_but_never_at_the_left_edge_going_back() {
        const CASES: [(f32, Reach, Way, bool); 6] = [
            (200.0, CODE, Way::Right, true),
            (200.0, CODE, Way::Left, true),
            (29.0, CODE, Way::Right, false),
            (30.0, CODE, Way::Right, true),
            (
                200.0,
                Reach {
                    before: 0.0,
                    ..CODE
                },
                Way::Right,
                false,
            ),
            (200.0, Reach { after: 1.0, ..CODE }, Way::Left, false),
        ];
        for (x, across, way, first) in CASES {
            let still = Touch::default();
            let touch = Touch { x, across, ..still };
            assert_eq!(touch.scrolls_first(way), first, "{way:?} at {x}");
        }
    }
}

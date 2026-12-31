use std::time::Instant;

use crate::page::Page;
use crate::page::place::Place;
use crate::page::sides::Sides;
use crate::slide::spring::Spring;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Settling {
    pub(crate) since: Instant,
    pub(crate) pages: [(Page, Place, Place); Page::COUNT],
}

const REST_POINTS: f32 = 0.05;
const REST_SHADE: f32 = 0.001;

impl Settling {
    pub(crate) fn of(
        &self,
        page: Page,
        now: Instant,
    ) -> (Place, Place) {
        self.pages
            .iter()
            .find(|(settling, ..)| *settling == page)
            .map_or_default(|(_, apart, speed)| self.eased((*apart, *speed), now))
    }

    pub(crate) fn is_over(
        &self,
        now: Instant,
    ) -> bool {
        self.pages.iter().all(|(page, ..)| {
            let nothing = (Place::default(), Place::default());
            self.of(*page, now) == nothing
        })
    }

    fn eased(
        &self,
        (apart, speed): (Place, Place),
        now: Instant,
    ) -> (Place, Place) {
        let elapsed = now.saturating_duration_since(self.since);
        let after = |start: (f32, f32)| Spring::Page.after(elapsed, start);
        let (left, right) = (
            after((apart.left, speed.left)),
            after((apart.right, speed.right)),
        );
        let shade = after((apart.shade, speed.shade));
        let at_left = after((apart.sides.left, speed.sides.left));
        let at_right = after((apart.sides.right, speed.sides.right));
        let still_apart = Place::between((left.0, right.0), (at_left.0, at_right.0));
        let still_apart = still_apart.shaded(shade.0);
        let still_moving = Place::between((left.1, right.1), (at_left.1, at_right.1));
        let still_moving = still_moving.shaded(shade.1);
        if is_at_rest(still_apart) && is_at_rest(still_moving) {
            return (Place::default(), Place::default());
        }
        (still_apart, still_moving)
    }
}

fn is_at_rest(place: Place) -> bool {
    let Sides { left, right } = place.sides;
    let edges = [place.left, place.right, left, right];
    let farthest = edges.map(f32::abs).into_iter().fold(0.0, f32::max);
    farthest < REST_POINTS && place.shade.abs() < REST_SHADE
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    const SIDES: Sides = Sides {
        left: 59.0,
        right: 84.0,
    };
    const APART: Place = Place {
        left: -360.0,
        right: 40.0,
        shade: 0.22,
        sides: SIDES,
    };
    const SPEED: Place = Place {
        left: 900.0,
        right: 0.0,
        shade: -1.0,
        sides: SIDES,
    };

    #[test]
    fn what_is_apart_starts_as_it_was_and_goes_away() {
        let since = Instant::now();
        let settling = Settling {
            since,
            pages: Page::ALL.map(|page| (page, APART, SPEED)),
        };
        let cases = [(0, false), (200, false), (3000, true)];
        assert_eq!(settling.of(Page::Code, since), (APART, SPEED));
        for (milliseconds, over) in cases {
            let now = since + Duration::from_millis(milliseconds);
            assert_eq!(settling.is_over(now), over, "after {milliseconds}");
            let left = settling.of(Page::Code, now).0.left.abs();
            assert_eq!(left == 0.0, over, "{left} after {milliseconds}");
        }
    }
}

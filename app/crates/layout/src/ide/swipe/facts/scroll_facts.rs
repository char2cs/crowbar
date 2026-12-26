use crate::ide::swipe::facts::guard::Guard;
use crate::ide::swipe::facts::reach::Reach;
use crate::ide::swipe::facts::swipe_part::SwipePart;
use crate::layout::tree::axis::Axis;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct ScrollFacts {
    pub handle: bool,
    pub x: Reach,
    pub y: Reach,
}

const EITHER_WAY: Reach = Reach::Scrolls {
    back: true,
    ahead: true,
};

impl ScrollFacts {
    pub const STILL: Self = Self {
        handle: false,
        x: Reach::Fixed,
        y: Reach::Fixed,
    };

    pub const KEEPS: Self = Self {
        handle: false,
        x: EITHER_WAY,
        y: EITHER_WAY,
    };

    #[must_use]
    pub fn yields(
        self,
        part: SwipePart,
        axis: Axis,
        scroll_delta: f32,
    ) -> Option<Guard> {
        if axis == Axis::Vertical && !self.takes_upright(part) {
            return None;
        }
        let reach = match axis {
            Axis::Horizontal => self.x,
            Axis::Vertical => self.y,
        };
        let Reach::Scrolls { back, ahead } = reach else {
            return Some(Guard::Free);
        };
        let toward_start = scroll_delta > 0.0 && back;
        let toward_end = scroll_delta < 0.0 && ahead;
        let can_move = toward_start || toward_end;
        (!can_move).then_some(Guard::AtEnd)
    }

    fn takes_upright(
        self,
        part: SwipePart,
    ) -> bool {
        match part {
            SwipePart::Chat => self.handle,
            SwipePart::TabBar => true,
            SwipePart::Content => self.handle || self.y == Reach::Fixed,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const BOTH: Reach = Reach::Scrolls {
        back: true,
        ahead: true,
    };
    const AT_START: Reach = Reach::Scrolls {
        back: false,
        ahead: true,
    };
    const AT_END: Reach = Reach::Scrolls {
        back: true,
        ahead: false,
    };

    const fn loose((x, y): (Reach, Reach)) -> ScrollFacts {
        let handle = false;
        ScrollFacts { handle, x, y }
    }

    const fn gripped((x, y): (Reach, Reach)) -> ScrollFacts {
        let handle = true;
        ScrollFacts { handle, x, y }
    }

    #[test]
    fn vertical_swipes_from_messages_are_never_taken() {
        let still = (Reach::Fixed, Reach::Fixed);
        let scrolling = (Reach::Fixed, AT_START);
        let cases = [
            (SwipePart::Chat, loose(still), [None; 2]),
            (SwipePart::Chat, loose(scrolling), [None; 2]),
            (SwipePart::Chat, gripped(still), [Some(Guard::Free); 2]),
            (SwipePart::TabBar, loose(still), [Some(Guard::Free); 2]),
            (SwipePart::Content, loose(still), [Some(Guard::Free); 2]),
            (SwipePart::Content, loose(scrolling), [None; 2]),
            (
                SwipePart::Content,
                gripped(scrolling),
                [None, Some(Guard::AtEnd)],
            ),
        ];
        for (part, found, expected) in cases {
            let upward_and_down =
                [-20.0, 20.0].map(|delta| found.yields(part, Axis::Vertical, delta));
            assert_eq!(upward_and_down, expected, "{part:?} {found:?}");
        }
    }

    #[test]
    fn facts_that_keep_never_yield() {
        let parts = [SwipePart::Chat, SwipePart::TabBar, SwipePart::Content];
        let ways = [Axis::Horizontal, Axis::Vertical]
            .into_iter()
            .flat_map(|axis| [(axis, -20.0), (axis, 20.0)]);
        for (axis, delta) in ways {
            let yielded = parts.map(|part| ScrollFacts::KEEPS.yields(part, axis, delta));
            assert_eq!(yielded, [None; 3], "{axis:?} {delta}");
        }
    }

    #[test]
    fn a_scroller_that_can_move_keeps_the_swipe() {
        let cases = [
            (BOTH, 20.0, None),
            (BOTH, -20.0, None),
            (AT_START, 20.0, Some(Guard::AtEnd)),
            (AT_START, -20.0, None),
            (AT_END, -20.0, Some(Guard::AtEnd)),
            (AT_END, 20.0, None),
            (Reach::Fixed, 20.0, Some(Guard::Free)),
        ];
        for (reach, delta, expected) in cases {
            let across = loose((reach, Reach::Fixed));
            let sideways = across.yields(SwipePart::Chat, Axis::Horizontal, delta);
            assert_eq!(sideways, expected, "x {reach:?} {delta}");
            let down = gripped((Reach::Fixed, reach));
            let upright = down.yields(SwipePart::Chat, Axis::Vertical, delta);
            assert_eq!(upright, expected, "y {reach:?} {delta}");
        }
    }
}

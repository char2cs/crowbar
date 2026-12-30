use std::time::{Duration, Instant};

use gpui::{Pixels, Point};
use sidebar::Row;
use ui::{CubicBezier, Glide, Motion};

const SPAN: Duration = Duration::from_millis(190);
const CURVE: CubicBezier = CubicBezier::new(0.2, 0.8, 0.2, 1.0);

#[derive(Debug, Clone)]
pub(crate) struct Landing {
    pub(crate) row: Row,
    from: Point<Pixels>,
    to: Point<Pixels>,
    share: Glide,
}

impl Landing {
    pub(crate) fn new(
        row: Row,
        way: (Point<Pixels>, Point<Pixels>),
        now: Instant,
        motion: Motion,
    ) -> Self {
        let (from, to) = way;
        let mut share = Glide::resting(0.0, SPAN, CURVE);
        share.go_to(1.0, now, motion);
        Self {
            row,
            from,
            to,
            share,
        }
    }

    pub(crate) fn at(
        &self,
        now: Instant,
        motion: Motion,
    ) -> Option<Point<Pixels>> {
        let is_flying = self.share.is_running(now, motion);
        let gone = self.share.value(now, motion);
        is_flying.then(|| self.from + (self.to - self.from) * gone)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px};

    use super::*;
    use crate::test_support::rows::thread;

    #[test]
    fn a_row_flies_to_its_line_and_is_done() {
        let start = Instant::now();
        let (from, to) = (point(px(0.0), px(0.0)), point(px(0.0), px(100.0)));
        let row = thread("a", 0, "Sync");
        let landing = Landing::new(row, (from, to), start, Motion::default());
        assert_eq!(landing.at(start, Motion::default()), Some(from));
        assert_eq!(landing.at(start + SPAN, Motion::default()), None);
        let halfway = start + SPAN / 2;
        assert_eq!(landing.at(halfway, Motion::reduced()), None);
    }
}

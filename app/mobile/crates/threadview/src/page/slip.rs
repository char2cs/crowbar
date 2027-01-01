use std::time::{Duration, Instant};

use sidebar::Row;
use ui::{CubicBezier, Glide, Motion};

pub(crate) const SPAN: Duration = Duration::from_millis(300);
const CURVE: CubicBezier = CubicBezier::new(0.2, 0.8, 0.2, 1.0);

#[derive(Debug, Clone)]
pub(crate) struct Slip {
    pub(crate) row: Row,
    share: Glide,
}

impl Slip {
    pub(crate) fn resting(row: Row) -> Self {
        Self {
            row,
            share: glide(1.0),
        }
    }

    pub(crate) fn arriving(
        row: Row,
        now: Instant,
        motion: Motion,
    ) -> Self {
        let mut share = glide(0.0);
        share.go_to(1.0, now, motion);
        Self { row, share }
    }

    pub(crate) fn stay(
        &mut self,
        row: Row,
        now: Instant,
        motion: Motion,
    ) {
        self.row = row;
        self.share.go_to(1.0, now, motion);
    }

    pub(crate) fn leave(
        &mut self,
        now: Instant,
        motion: Motion,
    ) {
        self.share.go_to(0.0, now, motion);
    }

    pub(crate) fn share(
        &self,
        now: Instant,
        motion: Motion,
    ) -> f32 {
        self.share.value(now, motion)
    }

    pub(crate) fn stays(&self) -> bool {
        self.share.target() > 0.0
    }

    pub(crate) fn is_moving(
        &self,
        now: Instant,
        motion: Motion,
    ) -> bool {
        self.share.is_running(now, motion)
    }
}

pub(crate) fn glide(share: f32) -> Glide {
    Glide::resting(share, SPAN, CURVE)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::rows::thread;

    #[test]
    fn a_row_that_comes_back_while_it_leaves_stays() {
        let (start, motion) = (Instant::now(), Motion::default());
        let row = || thread("a", 0, "Sync");
        let mut slip = Slip::resting(row());
        assert!(slip.stays() && !slip.is_moving(start, motion));
        slip.leave(start, motion);
        assert!(!slip.stays() && slip.is_moving(start, motion));
        let later = start + SPAN / 3;
        let held = slip.share(later, motion);
        slip.stay(row(), later, motion);
        assert!(slip.stays());
        assert!((slip.share(later, motion) - held).abs() < 0.01);
        assert!((slip.share(later + SPAN, motion) - 1.0).abs() < f32::EPSILON);
    }

    #[test]
    fn a_new_row_starts_with_no_height() {
        let (start, motion) = (Instant::now(), Motion::default());
        let slip = Slip::arriving(thread("a", 0, "Sync"), start, motion);
        assert!(slip.share(start, motion) <= 0.0);
        assert!(slip.share(start + SPAN, motion) >= 1.0);
    }
}

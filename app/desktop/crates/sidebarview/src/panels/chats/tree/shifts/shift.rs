use std::time::Instant;

use ui::{Glide, Motion};

use crate::panels::chats::tree::folds::{CURVE, SPAN};

pub(super) const WHOLE: f32 = 1.0;
pub(super) const GONE: f32 = 0.0;

#[derive(Debug)]
pub(super) struct Shift {
    depth: Glide,
    share: Glide,
}

impl Shift {
    pub(super) fn resting((depth, share): (f32, f32)) -> Self {
        Self {
            depth: Glide::resting(depth, SPAN, CURVE),
            share: Glide::resting(share, SPAN, CURVE),
        }
    }

    pub(super) fn go_to(
        &mut self,
        (depth, share): (f32, f32),
        (now, motion): (Instant, Motion),
    ) {
        if motion.is_reduced() {
            self.depth.snap(depth);
            self.share.snap(share);
        }
        self.depth.go_to(depth, now, motion);
        self.share.go_to(share, now, motion);
    }

    pub(super) fn closes(&self) -> bool {
        self.share.target() < WHOLE
    }

    pub(super) fn value(
        &self,
        (now, motion): (Instant, Motion),
    ) -> (f32, f32) {
        (self.depth.value(now, motion), self.share.value(now, motion))
    }

    pub(super) fn is_running(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        self.depth.is_running(now, motion) || self.share.is_running(now, motion)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_shift_glides_to_its_end_and_reduced_motion_is_there_at_once() {
        let start = Instant::now();
        let cases = [
            (Motion::default(), (1.5, 0.5), true),
            (Motion::reduced(), (1.0, GONE), false),
        ];
        for (motion, halfway, runs) in cases {
            let mut shift = Shift::resting((2.0, WHOLE));
            assert!(!shift.closes() && !shift.is_running((start, motion)));
            shift.go_to((1.0, GONE), (start, motion));
            let at = (start + SPAN / 2, motion);
            assert_eq!((shift.value(at), shift.is_running(at)), (halfway, runs));
            assert!(shift.closes());
            let landed = (start + SPAN, motion);
            assert_eq!(shift.value(landed), (1.0, GONE));
            assert!(!shift.is_running(landed), "at rest");
        }
    }
}

use std::cell::Cell;
use std::rc::Rc;
use std::time::{Duration, Instant};

use gpui::{Div, InteractiveElement, ParentElement, Pixels, Styled, div};
use slotview::Subtitle;
use ui::{Motion, Rotation};

const MORE_THAN_ONE: usize = 2;

#[derive(Clone)]
pub(crate) struct Turns {
    rotation: Rotation,
    now: Instant,
    motion: Motion,
    seen: Rc<Cell<bool>>,
}

impl Turns {
    pub(crate) fn new(
        rotation: Rotation,
        now: Instant,
        motion: Motion,
    ) -> Self {
        Self {
            rotation,
            now,
            motion,
            seen: Rc::default(),
        }
    }

    pub(crate) fn drawn(
        &self,
        subtitle: &Subtitle,
        height: Pixels,
        line: impl Fn(usize) -> Div,
    ) -> Div {
        if !subtitle.is_rotating() {
            return line(0);
        }
        self.keep_turning();
        let count = subtitle.len();
        let share = self.rotation.progress(self.now, count, self.motion);
        let slid = |at: usize, top: Pixels| {
            line(at)
                .debug_selector(move || format!("line {at}"))
                .absolute()
                .left_0()
                .top(top)
        };
        let leaves = self.rotation.previous(self.now, count, self.motion);
        let comes = self.rotation.index(self.now, count);
        div()
            .relative()
            .flex_1()
            .min_w_0()
            .h(height)
            .overflow_hidden()
            .children(leaves.map(|at| slid(at, height * -share)))
            .child(slid(comes, height * (1.0 - share)))
    }

    pub(crate) fn line_of(
        &self,
        subtitle: &Subtitle,
    ) -> usize {
        self.rotation.index(self.now, subtitle.len())
    }

    pub(crate) fn turn(&self) -> usize {
        self.rotation.index(self.now, usize::MAX)
    }

    pub(crate) fn keep_turning(&self) {
        self.seen.set(true);
    }

    pub(crate) fn wakes_in(&self) -> Option<Duration> {
        let share = self.rotation.progress(self.now, MORE_THAN_ONE, self.motion);
        let slides = share < 1.0;
        let next_frame = slides.then_some(Duration::ZERO);
        let wait = next_frame.unwrap_or_else(|| self.rotation.until_swap(self.now));
        self.seen.get().then_some(wait)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::rows::subtitle;

    #[test]
    fn only_what_rotates_wakes_and_only_a_slide_wants_frames() {
        let start = Instant::now();
        let swapped = start + Rotation::SWAP_EVERY;
        let slides = Motion::default();
        let cases = [
            (&["main"][..], swapped, slides, None),
            (
                &["main", "2 changes"],
                start,
                slides,
                Some(Rotation::SWAP_EVERY),
            ),
            (
                &["main", "2 changes"],
                swapped,
                slides,
                Some(Duration::ZERO),
            ),
            (
                &["main", "2 changes"],
                swapped,
                Motion::reduced(),
                Some(Rotation::SWAP_EVERY),
            ),
        ];
        for (texts, now, motion, wakes) in cases {
            let turns = Turns::new(Rotation::new(start), now, motion);
            turns.drawn(&subtitle(texts), Pixels::ZERO, |_| div());
            assert_eq!(turns.wakes_in(), wakes, "{texts:?} {motion:?}");
        }
    }
}

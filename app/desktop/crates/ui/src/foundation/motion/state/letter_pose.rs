use std::time::Duration;

use crate::foundation::motion::curve::spring::SPRING;

const MARK_DELAY: Duration = Duration::from_millis(500);
const MARK_FADE: Duration = Duration::from_millis(600);
const LETTER_DELAY: Duration = Duration::from_millis(800);
const LETTER_STAGGER: Duration = Duration::from_millis(35);
const LETTER_RISE: Duration = Duration::from_millis(600);
const LETTER_DROP: f32 = 50.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct LetterPose {
    pub offset_y: f32,
    pub alpha: f32,
}

impl LetterPose {
    pub const REST: Self = Self {
        offset_y: 0.0,
        alpha: 1.0,
    };

    #[must_use]
    pub fn risen(
        since: Duration,
        (duration, drop): (Duration, f32),
    ) -> Self {
        let shown = SPRING.over(since, duration);
        Self {
            offset_y: drop * (1.0 - shown),
            alpha: shown.min(1.0),
        }
    }

    #[must_use]
    pub fn letter(
        index: usize,
        elapsed: Duration,
    ) -> Self {
        let since = elapsed.saturating_sub(Self::letter_delay(index));
        Self::risen(since, (LETTER_RISE, LETTER_DROP))
    }

    #[must_use]
    pub fn letter_delay(index: usize) -> Duration {
        let waited = LETTER_STAGGER.saturating_mul(u32::try_from(index).unwrap_or(u32::MAX));
        LETTER_DELAY + waited
    }

    #[must_use]
    pub fn mark(elapsed: Duration) -> Self {
        Self::risen(elapsed.saturating_sub(MARK_DELAY), (MARK_FADE, 0.0))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Turn = (fn(Duration) -> LetterPose, u64, (f32, f32));

    const CASES: [Turn; 6] = [
        (|at| LetterPose::letter(0, at), 800, (50.0, 0.0)),
        (|at| LetterPose::letter(0, at), 1400, (0.0, 1.0)),
        (|at| LetterPose::letter(40, at), 800 + 40 * 35, (50.0, 0.0)),
        (
            |at| LetterPose::letter(40, at),
            800 + 40 * 35 + 600,
            (0.0, 1.0),
        ),
        (LetterPose::mark, 500, (0.0, 0.0)),
        (LetterPose::mark, 1100, (0.0, 1.0)),
    ];

    #[test]
    fn the_mark_fades_and_each_letter_waits_its_turn_and_then_rises() {
        for (posed, at, (offset_y, alpha)) in CASES {
            let found = posed(Duration::from_millis(at));
            assert_eq!(found, LetterPose { offset_y, alpha }, "at {at}");
        }
    }
}

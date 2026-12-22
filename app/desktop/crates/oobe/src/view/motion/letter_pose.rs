use std::time::Duration;

use ui::{CubicBezier, Easing, SPRING};

use crate::look::HEADING_LINES;

const LETTERS: usize = HEADING_LINES[0].len() + HEADING_LINES[1].len();
pub(crate) const BUTTON_ORDER: usize = LETTERS + 1;
const MARK_DELAY: Duration = Duration::from_millis(500);
const MARK_FADE: Duration = Duration::from_millis(600);
const LETTER_DELAY: Duration = Duration::from_millis(800);
const LETTER_STAGGER: Duration = Duration::from_millis(35);
const LETTER_RISE: Duration = Duration::from_millis(600);
const LETTER_DROP: f32 = 50.0;
const BUTTON_PAUSE: Duration = Duration::from_millis(350);
const BUTTON_RISE: Duration = Duration::from_millis(700);
const BUTTON_DROP: f32 = 20.0;
const LEAVE: Duration = Duration::from_millis(300);
const LEAVE_STAGGER: Duration = Duration::from_millis(8);
const LEAVE_LIFT: f32 = 14.0;
const EASE_IN: CubicBezier = CubicBezier::new(0.42, 0.0, 1.0, 1.0);

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct LetterPose {
    pub(crate) offset_y: f32,
    pub(crate) alpha: f32,
}

impl LetterPose {
    pub(crate) const REST: Self = Self {
        offset_y: 0.0,
        alpha: 1.0,
    };
}

pub(crate) fn eased(
    elapsed: Duration,
    duration: Duration,
    curve: Easing,
) -> f32 {
    if elapsed >= duration {
        return 1.0;
    }
    if elapsed.is_zero() {
        return 0.0;
    }
    curve.ease(elapsed.as_secs_f32() / duration.as_secs_f32())
}

pub(crate) fn staggered(
    step: Duration,
    index: usize,
) -> Duration {
    step.saturating_mul(u32::try_from(index).unwrap_or(u32::MAX))
}

fn risen(
    since: Duration,
    (duration, drop): (Duration, f32),
) -> LetterPose {
    let shown = eased(since, duration, SPRING);
    LetterPose {
        offset_y: drop * (1.0 - shown),
        alpha: shown.min(1.0),
    }
}

pub(crate) fn letter_pose(
    index: usize,
    elapsed: Duration,
) -> LetterPose {
    let delay = LETTER_DELAY + staggered(LETTER_STAGGER, index);
    risen(elapsed.saturating_sub(delay), (LETTER_RISE, LETTER_DROP))
}

pub(crate) fn mark_pose(elapsed: Duration) -> LetterPose {
    risen(elapsed.saturating_sub(MARK_DELAY), (MARK_FADE, 0.0))
}

fn button_delay() -> Duration {
    LETTER_DELAY + staggered(LETTER_STAGGER, LETTERS) + BUTTON_PAUSE
}

pub(crate) fn button_pose(elapsed: Duration) -> LetterPose {
    let since = elapsed.saturating_sub(button_delay());
    risen(since, (BUTTON_RISE, BUTTON_DROP))
}

pub(crate) fn rise_lasts() -> Duration {
    button_delay() + BUTTON_RISE
}

pub(crate) fn leave_pose(
    order: usize,
    elapsed: Duration,
) -> LetterPose {
    let since = elapsed.saturating_sub(staggered(LEAVE_STAGGER, order));
    let gone = eased(since, LEAVE, EASE_IN.into());
    LetterPose {
        offset_y: -LEAVE_LIFT * gone,
        alpha: 1.0 - gone,
    }
}

pub(crate) fn leave_lasts() -> Duration {
    staggered(LEAVE_STAGGER, BUTTON_ORDER) + LEAVE
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    type Turn = (usize, u64, (f32, f32));

    fn pose(
        offset_y: f32,
        alpha: f32,
    ) -> LetterPose {
        LetterPose { offset_y, alpha }
    }

    #[test]
    fn each_letter_waits_its_turn_and_then_rises() {
        const CASES: [Turn; 4] = [
            (0, 800, (50.0, 0.0)),
            (0, 1400, (0.0, 1.0)),
            (40, 800 + 40 * 35, (50.0, 0.0)),
            (40, 800 + 40 * 35 + 600, (0.0, 1.0)),
        ];
        for (index, at, (offset_y, alpha)) in CASES {
            let found = letter_pose(index, Duration::from_millis(at));
            assert_eq!(found, pose(offset_y, alpha), "{index} at {at}");
        }
    }

    #[test]
    fn the_mark_fades_the_button_follows_the_letters_and_all_leave_in_turn() {
        type Case = (fn(Duration) -> LetterPose, u64, (f32, f32));
        let cases: [Case; 6] = [
            (mark_pose, 500, (0.0, 0.0)),
            (mark_pose, 1100, (0.0, 1.0)),
            (button_pose, 800 + 41 * 35 + 350, (20.0, 0.0)),
            (button_pose, 800 + 41 * 35 + 350 + 700, (0.0, 1.0)),
            (|at| leave_pose(2, at), 16, (0.0, 1.0)),
            (|at| leave_pose(2, at), 316, (-14.0, 0.0)),
        ];
        for (posed, at, (offset_y, alpha)) in cases {
            let found = posed(Duration::from_millis(at));
            assert_eq!(found, pose(offset_y, alpha), "at {at}");
        }
    }
}

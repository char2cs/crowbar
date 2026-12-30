use std::time::Duration;

use ui::{CubicBezier, Easing, LetterPose};

use crate::look::HEADING_LINES;

const LETTERS: usize = HEADING_LINES[0].len() + HEADING_LINES[1].len();
pub(crate) const BUTTON_ORDER: usize = LETTERS + 1;
const BUTTON_PAUSE: Duration = Duration::from_millis(350);
const BUTTON_RISE: Duration = Duration::from_millis(700);
const BUTTON_DROP: f32 = 20.0;
const LEAVE: Duration = Duration::from_millis(300);
const LEAVE_STAGGER: Duration = Duration::from_millis(8);
const LEAVE_LIFT: f32 = 14.0;
const EASE_IN: CubicBezier = CubicBezier::new(0.42, 0.0, 1.0, 1.0);

pub(crate) fn staggered(
    step: Duration,
    index: usize,
) -> Duration {
    step.saturating_mul(u32::try_from(index).unwrap_or(u32::MAX))
}

fn button_delay() -> Duration {
    LetterPose::letter_delay(LETTERS) + BUTTON_PAUSE
}

pub(crate) fn button_pose(elapsed: Duration) -> LetterPose {
    let since = elapsed.saturating_sub(button_delay());
    LetterPose::risen(since, (BUTTON_RISE, BUTTON_DROP))
}

pub(crate) fn rise_lasts() -> Duration {
    button_delay() + BUTTON_RISE
}

pub(crate) fn leave_pose(
    order: usize,
    elapsed: Duration,
) -> LetterPose {
    let since = elapsed.saturating_sub(staggered(LEAVE_STAGGER, order));
    let gone = Easing::from(EASE_IN).over(since, LEAVE);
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

    fn pose(
        offset_y: f32,
        alpha: f32,
    ) -> LetterPose {
        LetterPose { offset_y, alpha }
    }

    #[test]
    fn the_button_follows_the_letters_and_all_leave_in_turn() {
        type Case = (fn(Duration) -> LetterPose, u64, (f32, f32));
        let cases: [Case; 4] = [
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

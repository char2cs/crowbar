use std::time::Duration;

use ui::{LetterPose, LetterRise};

use crate::journey::stop_of;

pub(crate) const LINES: [&str; 3] = ["The IDE where", "agents do the", "heavy lifting."];
const TRACKING: f32 = -0.012;
const LATE_RISE: (Duration, f32) = (Duration::from_millis(700), 20.0);
const WORDS_COME: Duration = Duration::from_millis(2450);
const BUTTON_COMES: Duration = Duration::from_millis(2600);
const LEAVES: f32 = 3.4;
const EACH: f32 = 0.04;
const LIFT: f32 = 14.0;

pub(crate) fn button_pose(elapsed: Duration) -> LetterPose {
    LetterPose::risen(elapsed.saturating_sub(BUTTON_COMES), LATE_RISE)
}

pub(crate) fn words_pose(elapsed: Duration) -> LetterPose {
    LetterPose::risen(elapsed.saturating_sub(WORDS_COME), LATE_RISE)
}

pub(crate) fn leaving(
    pose: LetterPose,
    distance: f32,
    index: usize,
) -> LetterPose {
    let order = stop_of(index) * EACH;
    let turned = distance.mul_add(LEAVES, order);
    LetterPose {
        offset_y: (turned * LIFT).min(0.0) + pose.offset_y,
        alpha: (1.0 + turned).clamp(0.0, 1.0) * pose.alpha,
    }
}

pub(crate) fn line(
    at: usize,
    distance: f32,
    entrance: Option<Duration>,
) -> LetterRise {
    let before: usize = LINES.iter().take(at).map(|line| line.len()).sum();
    LetterRise::new(LINES.get(at).unwrap_or(&""), TRACKING, move |glyph| {
        let index = before + glyph;
        let risen = entrance.map_or(LetterPose::REST, |now| LetterPose::letter(index, now));
        leaving(risen, distance, index + 1)
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_first_letters_leave_first() {
        const CASES: [(f32, usize, f32); 4] = [
            (0.0, 0, 1.0),
            (-0.2, 0, 0.32),
            (-0.2, 10, 0.72),
            (-1.0, 40, 0.0),
        ];
        for (distance, index, alpha) in CASES {
            let pose = leaving(LetterPose::REST, distance, index);
            assert!((pose.alpha - alpha).abs() < 1e-3, "{index}: {pose:?}");
            assert!(pose.offset_y <= 0.0, "they go up");
        }
    }

    #[test]
    fn the_words_and_then_the_button_come_after_the_letters() {
        let at = Duration::from_millis(2500);
        assert!(words_pose(at).alpha > button_pose(at).alpha);
        let later = Duration::from_millis(3300);
        assert!((button_pose(later).alpha - 1.0).abs() < 1e-6);
    }
}

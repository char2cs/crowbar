use std::time::{Duration, Instant};

use ui::{CubicBezier, Easing, LetterPose, SPRING, StagePose};

use crate::view::motion::letter_pose::{leave_pose, staggered};
use crate::view::motion::step_motion::{DEPARTURE, STEP_OUT, StepMotion};
use crate::view::screen::Screen;

const FORWARD: f32 = 1.0;
const BACKWARD: f32 = -1.0;
const OUT_SHIFT: f32 = 80.0;
const IN_SHIFT: f32 = 120.0;
const HEADER_IN: Duration = Duration::from_millis(450);
const HEADER_STAGGER: Duration = Duration::from_millis(30);
const BODY_IN: Duration = Duration::from_millis(250);
const PANEL_IN: Duration = Duration::from_millis(450);
const EASE_IN: CubicBezier = CubicBezier::new(0.42, 0.0, 1.0, 1.0);
const EASE_OUT: CubicBezier = CubicBezier::new(0.0, 0.0, 0.58, 1.0);

fn direction((from, to): (Screen, Screen)) -> f32 {
    if to < from {
        return BACKWARD;
    }
    FORWARD
}

fn ground(screen: Screen) -> f32 {
    if screen == Screen::PickColors {
        return 0.0;
    }
    1.0
}

fn leaving_header(
    elapsed: Duration,
    turn: (Screen, Screen),
) -> StagePose {
    let gone = Easing::from(EASE_IN).over(elapsed, STEP_OUT);
    StagePose {
        offset_x: -OUT_SHIFT * direction(turn) * gone,
        alpha: 1.0 - gone,
    }
}

fn entering_header(
    elapsed: Duration,
    (index, turn): (usize, (Screen, Screen)),
) -> StagePose {
    let waited = elapsed.saturating_sub(staggered(HEADER_STAGGER, index));
    let shown = SPRING.over(waited, HEADER_IN);
    StagePose {
        offset_x: IN_SHIFT * direction(turn) * (1.0 - shown),
        alpha: shown.min(1.0),
    }
}

impl StepMotion {
    pub(crate) fn stage_alpha(
        self,
        now: Instant,
    ) -> f32 {
        match self {
            Self::Departing { since } => {
                1.0 - Easing::from(EASE_IN).over(now.duration_since(since), DEPARTURE)
            },
            Self::Gone => 0.0,
            _ => 1.0,
        }
    }

    pub(crate) fn fill_alpha(
        self,
        screen: Screen,
        now: Instant,
    ) -> f32 {
        let Self::Leaving { since, from, to } = self else {
            return ground(screen);
        };
        let gone = Easing::from(EASE_IN).over(now.duration_since(since), STEP_OUT);
        ground(from) + (ground(to) - ground(from)) * gone
    }

    pub(crate) fn welcome(
        self,
        (order, rising): (usize, impl Fn(Duration) -> LetterPose),
        now: Instant,
    ) -> LetterPose {
        match self {
            Self::Unshown => rising(Duration::ZERO),
            Self::Rising { since } => rising(now.duration_since(since)),
            Self::Leaving {
                since,
                from: Screen::Welcome,
                ..
            } => leave_pose(order, now.duration_since(since)),
            _ => LetterPose::REST,
        }
    }

    pub(crate) fn header(
        self,
        index: usize,
        now: Instant,
    ) -> StagePose {
        match self {
            Self::Leaving { since, from, to } => {
                leaving_header(now.duration_since(since), (from, to))
            },
            Self::Entering { since, from, to } => {
                entering_header(now.duration_since(since), (index, (from, to)))
            },
            _ => StagePose::REST,
        }
    }

    pub(crate) fn body_alpha(
        self,
        now: Instant,
    ) -> f32 {
        match self {
            Self::Leaving { since, .. } => {
                1.0 - Easing::from(EASE_IN).over(now.duration_since(since), STEP_OUT)
            },
            Self::Entering { since, .. } => {
                Easing::from(EASE_OUT).over(now.duration_since(since), BODY_IN)
            },
            _ => 1.0,
        }
    }

    pub(crate) fn panel_alpha(
        self,
        now: Instant,
    ) -> f32 {
        let Self::Entering {
            since,
            from: Screen::Welcome,
            ..
        } = self
        else {
            return 1.0;
        };
        Easing::from(EASE_OUT).over(now.duration_since(since), PANEL_IN)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_fill_fades_out_on_the_way_to_the_colours() {
        let since = Instant::now();
        let turning = StepMotion::Leaving {
            since,
            from: Screen::AddSpace,
            to: Screen::PickColors,
        };
        let at = |elapsed| turning.fill_alpha(Screen::AddSpace, since + elapsed);
        assert!((at(Duration::ZERO) - 1.0).abs() < 1e-6, "filled");
        assert!(at(STEP_OUT) < 1e-6, "clear");
        let resting = StepMotion::Still.fill_alpha(Screen::PickColors, since);
        assert!(resting < 1e-6, "the backdrop shows");
    }
}

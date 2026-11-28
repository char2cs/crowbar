use std::time::{Duration, Instant};

use ui::{CubicBezier, Motion, SPRING, StagePose};

use crate::screen::Screen;
use crate::view::letter_pose::{LetterPose, eased, leave_lasts, leave_pose, rise_lasts, staggered};

const STEP_OUT: Duration = Duration::from_millis(120);
const FORWARD: f32 = 1.0;
const BACKWARD: f32 = -1.0;
const OUT_SHIFT: f32 = 80.0;
const IN_SHIFT: f32 = 120.0;
const HEADER_IN: Duration = Duration::from_millis(450);
const HEADER_STAGGER: Duration = Duration::from_millis(30);
const BODY_IN: Duration = Duration::from_millis(250);
const PANEL_IN: Duration = Duration::from_millis(450);
const ENTERING: Duration = Duration::from_millis(510);
const EASE_IN: CubicBezier = CubicBezier::new(0.42, 0.0, 1.0, 1.0);
const EASE_OUT: CubicBezier = CubicBezier::new(0.0, 0.0, 0.58, 1.0);

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum StepMotion {
    Unshown,
    Rising { since: Instant },
    Leaving { since: Instant, from: Screen },
    Entering { since: Instant, from: Screen },
    Still,
}

fn after(from: Screen) -> Screen {
    match from {
        Screen::AddSpace => Screen::SystemCheck,
        other => other.next(),
    }
}

fn direction(from: Screen) -> f32 {
    match from {
        Screen::AddSpace => BACKWARD,
        _ => FORWARD,
    }
}

fn lasts(from: Screen) -> Duration {
    match from {
        Screen::Welcome => leave_lasts(),
        _ => STEP_OUT,
    }
}

fn leaving_header(
    elapsed: Duration,
    from: Screen,
) -> StagePose {
    let gone = eased(elapsed, STEP_OUT, EASE_IN.into());
    StagePose {
        offset_x: -OUT_SHIFT * direction(from) * gone,
        alpha: 1.0 - gone,
    }
}

fn entering_header(
    elapsed: Duration,
    (index, from): (usize, Screen),
) -> StagePose {
    let waited = elapsed.saturating_sub(staggered(HEADER_STAGGER, index));
    let shown = eased(waited, HEADER_IN, SPRING);
    StagePose {
        offset_x: IN_SHIFT * direction(from) * (1.0 - shown),
        alpha: shown.min(1.0),
    }
}

impl StepMotion {
    pub(crate) fn is_leaving(self) -> bool {
        matches!(self, Self::Leaving { .. })
    }

    pub(crate) fn advance(
        self,
        screen: Screen,
        (now, motion): (Instant, Motion),
    ) -> (Self, Screen) {
        let past = |since: Instant, length: Duration| now.duration_since(since) >= length;
        match self {
            Self::Leaving { from, .. } if motion.is_reduced() => (Self::Still, after(from)),
            _ if motion.is_reduced() => (Self::Still, screen),
            Self::Unshown => (Self::Rising { since: now }, screen),
            Self::Rising { since } if past(since, rise_lasts()) => (Self::Still, screen),
            Self::Leaving { since, from } if past(since, lasts(from)) => {
                (Self::Entering { since: now, from }, after(from))
            },
            Self::Entering { since, .. } if past(since, ENTERING) => (Self::Still, screen),
            held => (held, screen),
        }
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
            Self::Leaving { since, from } => leaving_header(now.duration_since(since), from),
            Self::Entering { since, from } => {
                entering_header(now.duration_since(since), (index, from))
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
                1.0 - eased(now.duration_since(since), STEP_OUT, EASE_IN.into())
            },
            Self::Entering { since, .. } => {
                eased(now.duration_since(since), BODY_IN, EASE_OUT.into())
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
        } = self
        else {
            return 1.0;
        };
        eased(now.duration_since(since), PANEL_IN, EASE_OUT.into())
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use store::{Tool, ToolReport};
    use ui::Motion;

    use super::*;
    use crate::test_support::FakeCheck;
    use crate::view::tests::{click, open, screen_of, wait};

    fn ready() -> Rc<FakeCheck> {
        let check = Rc::new(FakeCheck::default());
        let installed = ToolReport {
            installed: true,
            ..ToolReport::default()
        };
        check.answer(Tool::Git, installed);
        check
    }

    #[gpui::test]
    fn the_step_swaps_after_the_old_one_has_left(cx: &mut TestAppContext) {
        let (view, cx) = open(cx, Screen::SystemCheck, &ready());
        click(cx, "oobe-continue");
        assert_eq!(screen_of(&view, cx), Screen::SystemCheck, "leaving");
        wait(cx, Duration::from_millis(100));
        click(cx, "oobe-continue");
        assert_eq!(screen_of(&view, cx), Screen::SystemCheck, "still leaving");
        wait(cx, Duration::from_millis(20));
        assert_eq!(
            screen_of(&view, cx),
            Screen::AddSpace,
            "a second press is ignored"
        );
    }

    #[gpui::test]
    fn reduced_motion_swaps_steps_at_once(cx: &mut TestAppContext) {
        let (view, cx) = open(cx, Screen::SystemCheck, &ready());
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        click(cx, "oobe-continue");
        assert_eq!(screen_of(&view, cx), Screen::AddSpace);
    }
}

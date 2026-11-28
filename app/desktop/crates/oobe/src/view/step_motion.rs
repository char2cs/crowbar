use std::time::{Duration, Instant};

use ui::Motion;

use crate::screen::Screen;
use crate::view::letter_pose::{leave_lasts, rise_lasts};

pub(crate) const STEP_OUT: Duration = Duration::from_millis(120);
const ENTERING: Duration = Duration::from_millis(510);
pub(crate) const DEPARTURE: Duration = Duration::from_millis(300);

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum StepMotion {
    Unshown,
    Rising {
        since: Instant,
    },
    Leaving {
        since: Instant,
        from: Screen,
        to: Screen,
    },
    Entering {
        since: Instant,
        from: Screen,
        to: Screen,
    },
    Departing {
        since: Instant,
    },
    Gone,
    Still,
}

fn lasts(from: Screen) -> Duration {
    match from {
        Screen::Welcome => leave_lasts(),
        _ => STEP_OUT,
    }
}

impl StepMotion {
    pub(crate) fn is_leaving(self) -> bool {
        matches!(self, Self::Leaving { .. }) || self.is_departing()
    }

    pub(crate) fn is_departing(self) -> bool {
        matches!(self, Self::Departing { .. } | Self::Gone)
    }

    pub(crate) fn needs_frames(self) -> bool {
        !matches!(self, Self::Still | Self::Gone)
    }

    pub(crate) fn advance(
        self,
        screen: Screen,
        (now, motion): (Instant, Motion),
    ) -> (Self, Screen) {
        let past = |since: Instant, length: Duration| now.duration_since(since) >= length;
        match self {
            Self::Departing { since } if past(since, DEPARTURE) => (Self::Gone, screen),
            Self::Departing { .. } | Self::Gone => (self, screen),
            Self::Leaving { to, .. } if motion.is_reduced() => (Self::Still, to),
            _ if motion.is_reduced() => (Self::Still, screen),
            Self::Unshown => (Self::Rising { since: now }, screen),
            Self::Rising { since } if past(since, rise_lasts()) => (Self::Still, screen),
            Self::Leaving { since, from, to } if past(since, lasts(from)) => (
                Self::Entering {
                    since: now,
                    from,
                    to,
                },
                to,
            ),
            Self::Entering { since, .. } if past(since, ENTERING) => (Self::Still, screen),
            held => (held, screen),
        }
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

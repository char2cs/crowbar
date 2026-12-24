use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{Duration, Instant, SystemTime};

use gpui::{AnyWindowHandle, App};

use crate::shell::ports::device::clock::Clock;
use crate::system::adapters::desktop::system_clock::SystemClock;
use crate::system::automation::input::pointer::mouse;

const LONGEST_FRAME: Duration = Duration::from_millis(64);
const ANIMATED_SPAN: Duration = Duration::from_secs(4);

#[derive(Debug, Default)]
pub(crate) struct DrivenClock {
    system: SystemClock,
    advanced_millis: AtomicU64,
}

impl DrivenClock {
    pub(super) fn advance(
        &self,
        by: Duration,
    ) {
        let millis = u64::try_from(by.as_millis()).unwrap_or(u64::MAX);
        let mut held = self.advanced_millis.load(Ordering::SeqCst);
        while let Err(seen) = self.advanced_millis.compare_exchange_weak(
            held,
            held.saturating_add(millis),
            Ordering::SeqCst,
            Ordering::SeqCst,
        ) {
            held = seen;
        }
    }

    pub(super) fn run_through(
        &self,
        by: Duration,
        window: AnyWindowHandle,
        cx: &mut App,
    ) -> gpui::Result<()> {
        let mut animated = by.min(ANIMATED_SPAN);
        while !animated.is_zero() {
            let step = animated.min(LONGEST_FRAME);
            self.draw_after(step, window, cx)?;
            animated -= step;
        }
        self.draw_after(by.saturating_sub(ANIMATED_SPAN), window, cx)
    }

    fn draw_after(
        &self,
        step: Duration,
        window: AnyWindowHandle,
        cx: &mut App,
    ) -> gpui::Result<()> {
        self.advance(step);
        window.update(cx, |_, window, cx| mouse::redraw(window, cx))
    }

    fn advanced(&self) -> Duration {
        Duration::from_millis(self.advanced_millis.load(Ordering::SeqCst))
    }
}

impl Clock for DrivenClock {
    fn wall(&self) -> SystemTime {
        self.system.wall() + self.advanced()
    }

    fn instant(&self) -> Instant {
        self.system.instant() + self.advanced()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const STEPS: &[&[u64]] = &[&[], &[1_000], &[250, 750], &[60_000, 1, 0]];

    fn advance_all(
        clock: &DrivenClock,
        steps: &[u64],
    ) {
        for millis in steps {
            clock.advance(Duration::from_millis(*millis));
        }
    }

    #[test]
    fn readings_move_by_at_least_what_was_advanced() {
        for steps in STEPS {
            let clock = DrivenClock::default();
            let (wall, instant) = (clock.wall(), clock.instant());
            advance_all(&clock, steps);
            let total = Duration::from_millis(steps.iter().sum());
            assert!(clock.wall() >= wall + total, "{steps:?} wall");
            assert!(clock.instant() >= instant + total, "{steps:?} instant");
        }
    }

    #[test]
    fn an_advance_beyond_the_range_saturates() {
        let clock = DrivenClock::default();
        clock.advance(Duration::from_millis(u64::MAX));
        clock.advance(Duration::from_secs(1));
        assert_eq!(
            clock.advanced(),
            Duration::from_millis(u64::MAX),
            "saturated"
        );
    }
}

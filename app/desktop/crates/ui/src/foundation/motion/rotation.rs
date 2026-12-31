use std::time::{Duration, Instant};

use crate::foundation::motion::Motion;

const SLIDE_FOR: Duration = Duration::from_millis(180);

#[derive(Clone, Copy, Debug)]
pub struct Rotation {
    epoch: Instant,
}

impl Rotation {
    pub const SWAP_EVERY: Duration = Duration::from_secs(4);

    #[must_use]
    pub fn new(epoch: Instant) -> Self {
        Self { epoch }
    }

    #[must_use]
    pub fn index(
        &self,
        now: Instant,
        count: usize,
    ) -> usize {
        if count == 0 {
            return 0;
        }
        self.cycle(now) % count
    }

    #[must_use]
    pub fn previous(
        &self,
        now: Instant,
        count: usize,
        motion: Motion,
    ) -> Option<usize> {
        if self.progress(now, count, motion) >= 1.0 {
            return None;
        }
        Some((self.index(now, count) + count - 1) % count)
    }

    #[must_use]
    pub fn progress(
        &self,
        now: Instant,
        count: usize,
        motion: Motion,
    ) -> f32 {
        let is_static = count < 2 || self.cycle(now) == 0;
        if is_static || motion.is_reduced() {
            return 1.0;
        }
        self.since_swap(now).div_duration_f32(SLIDE_FOR).min(1.0)
    }

    #[must_use]
    pub fn until_swap(
        &self,
        now: Instant,
    ) -> Duration {
        Self::SWAP_EVERY.saturating_sub(self.since_swap(now))
    }

    fn since_swap(
        &self,
        now: Instant,
    ) -> Duration {
        let elapsed = now.saturating_duration_since(self.epoch);
        let nanos = elapsed.as_nanos() % Self::SWAP_EVERY.as_nanos();
        Duration::from_nanos(u64::try_from(nanos).unwrap_or_default())
    }

    fn cycle(
        &self,
        now: Instant,
    ) -> usize {
        let elapsed = now.saturating_duration_since(self.epoch);
        (elapsed.as_nanos() / Self::SWAP_EVERY.as_nanos()) as usize
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn ms(millis: u64) -> Duration {
        Duration::from_millis(millis)
    }

    #[test]
    fn rows_share_one_clock_and_swap_every_four_seconds() {
        let epoch = Instant::now();
        let rotation = Rotation::new(epoch);
        let cases = [
            ("start", 0, 3, 0),
            ("just before the swap", 3_999, 3, 0),
            ("first swap", 4_000, 3, 1),
            ("second swap", 8_000, 3, 2),
            ("wraps around", 12_000, 3, 0),
            ("one item is static", 9_000, 1, 0),
            ("none", 9_000, 0, 0),
        ];
        for (name, at, count, expected) in cases {
            let now = epoch + ms(at);
            assert_eq!(rotation.index(now, count), expected, "{name}");
            let next = now + rotation.until_swap(now);
            assert_eq!(next, epoch + ms((at / 4_000 + 1) * 4_000), "{name}");
        }
    }

    #[test]
    fn a_swap_slides_for_180_ms_then_settles() {
        let epoch = Instant::now();
        let rotation = Rotation::new(epoch);
        let motion = Motion::default();
        let cases = [
            ("first item is not slid into", 100, 3, 1.0, None),
            ("swap begins", 4_000, 3, 0.0, Some(0)),
            ("halfway", 4_090, 3, 0.5, Some(0)),
            ("settled", 4_180, 3, 1.0, None),
            (
                "later swap leaves the previous item",
                8_090,
                3,
                0.5,
                Some(1),
            ),
            ("wrap leaves the last item", 12_000, 3, 0.0, Some(2)),
            ("one item never slides", 4_000, 1, 1.0, None),
        ];
        for (name, at, count, progress, previous) in cases {
            let now = epoch + ms(at);
            assert_eq!(rotation.progress(now, count, motion), progress, "{name}");
            assert_eq!(rotation.previous(now, count, motion), previous, "{name}");
        }
    }

    #[test]
    fn reduced_motion_cuts_the_swap() {
        let epoch = Instant::now();
        let rotation = Rotation::new(epoch);
        let now = epoch + ms(4_050);
        assert_eq!(rotation.index(now, 3), 1, "still swaps");
        assert_eq!(
            rotation.progress(now, 3, Motion::reduced()),
            1.0,
            "no slide"
        );
        assert_eq!(rotation.previous(now, 3, Motion::reduced()), None, "cut");
    }

    #[test]
    fn a_clock_before_the_epoch_reads_the_first_item() {
        let epoch = Instant::now() + Duration::from_secs(10);
        let rotation = Rotation::new(epoch);
        assert_eq!(rotation.index(Instant::now(), 3), 0, "clamped to epoch");
    }
}

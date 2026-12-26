use std::collections::VecDeque;
use std::time::{Duration, Instant};

const WINDOW: Duration = Duration::from_millis(80);

#[derive(Debug)]
pub(super) struct OverviewTrail {
    seen: VecDeque<(Instant, f32)>,
}

impl OverviewTrail {
    pub(super) fn starting(
        at: Instant,
        progress: f32,
    ) -> Self {
        Self {
            seen: VecDeque::from([(at, progress)]),
        }
    }

    pub(super) fn push(
        &mut self,
        at: Instant,
        progress: f32,
    ) {
        self.seen.push_back((at, progress));
        while self
            .seen
            .front()
            .is_some_and(|&(old, _)| at.saturating_duration_since(old) > WINDOW)
        {
            self.seen.pop_front();
        }
    }

    pub(super) fn velocity(
        &self,
        lift: Instant,
    ) -> f32 {
        let mut recent = self
            .seen
            .iter()
            .filter(|&&(at, _)| lift.saturating_duration_since(at) <= WINDOW);
        let (Some(&(first, from)), Some(&(last, to))) = (recent.next(), recent.next_back()) else {
            return 0.0;
        };
        let span = last.saturating_duration_since(first).as_secs_f32();
        if span <= 0.0 {
            return 0.0;
        }
        (to - from) / span
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (&'static str, &'static [(u64, f32)], u64, f32);

    const CASES: &[Case] = &[
        ("a steady drag", &[(0, 0.0), (16, 0.1), (32, 0.2)], 40, 6.25),
        (
            "only the last 80 ms count",
            &[(0, 0.0), (100, 0.0), (150, 0.1), (180, 0.4)],
            180,
            5.0,
        ),
        ("backwards", &[(0, 0.5), (50, 0.25)], 50, -5.0),
        (
            "fingers resting before the lift",
            &[(0, 0.0), (16, 0.3), (32, 0.6)],
            300,
            0.0,
        ),
        ("one sample", &[(0, 0.4)], 8, 0.0),
        ("two at one instant", &[(0, 0.0), (0, 0.2)], 0, 0.0),
    ];

    fn fed(
        points: &[(u64, f32)],
        start: Instant,
    ) -> OverviewTrail {
        let at = |millis| start + Duration::from_millis(millis);
        let (first, rest) = points.split_first().unwrap();
        let mut trail = OverviewTrail::starting(at(first.0), first.1);
        for &(millis, progress) in rest {
            trail.push(at(millis), progress);
        }
        trail
    }

    #[test]
    fn the_velocity_is_that_of_the_samples_just_before_the_lift() {
        for &(name, points, lift, wanted) in CASES {
            let start = Instant::now();
            let lifted = start + Duration::from_millis(lift);
            let found = fed(points, start).velocity(lifted);
            assert!((found - wanted).abs() < 1e-4, "{name}: {found}");
        }
    }
}

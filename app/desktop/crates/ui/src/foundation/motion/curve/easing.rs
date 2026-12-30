use std::time::Duration;

use crate::foundation::motion::curve::cubic_bezier::CubicBezier;

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum Easing {
    Bezier(CubicBezier),
    Samples(&'static [f32]),
    Stops(&'static [(f32, f32)]),
}

impl Easing {
    pub fn ease(
        &self,
        t: f32,
    ) -> f32 {
        let t = t.clamp(0.0, 1.0);
        match *self {
            Self::Bezier(curve) => curve.ease(t),
            Self::Samples(samples) => along(spaced(samples), t),
            Self::Stops(stops) => along(stops.iter().copied(), t),
        }
    }

    pub fn over(
        &self,
        elapsed: Duration,
        duration: Duration,
    ) -> f32 {
        if elapsed >= duration {
            return 1.0;
        }
        if elapsed.is_zero() {
            return 0.0;
        }
        self.ease(elapsed.as_secs_f32() / duration.as_secs_f32())
    }
}

impl From<CubicBezier> for Easing {
    fn from(curve: CubicBezier) -> Self {
        Self::Bezier(curve)
    }
}

fn spaced(samples: &'static [f32]) -> impl Iterator<Item = (f32, f32)> {
    let last = position(samples.len().saturating_sub(1).max(1));
    let indexed = samples.iter().enumerate();
    indexed.map(move |(index, &value)| (position(index) / last, value))
}

fn position(index: usize) -> f32 {
    u16::try_from(index).map_or_else(|_| f32::from(u16::MAX), f32::from)
}

fn along(
    mut points: impl Iterator<Item = (f32, f32)>,
    t: f32,
) -> f32 {
    let Some(first) = points.next() else {
        return t;
    };
    let reached = points.try_fold(first, |before, after| step(before, after, t));
    match reached {
        Ok((_, held)) => held,
        Err(eased) => eased,
    }
}

fn step(
    before: (f32, f32),
    after: (f32, f32),
    t: f32,
) -> Result<(f32, f32), f32> {
    if after.0 < t {
        return Ok(after);
    }
    Err(between(before, after, t))
}

fn between(
    before: (f32, f32),
    after: (f32, f32),
    t: f32,
) -> f32 {
    let span = after.0 - before.0;
    if span <= 0.0 {
        return after.1;
    }
    before.1 + (after.1 - before.1) * ((t - before.0) / span).clamp(0.0, 1.0)
}

#[cfg(test)]
mod tests {
    use super::*;

    const HALVES: Easing = Easing::Samples(&[0.0, 0.5, 1.0]);
    const LATE: Easing = Easing::Stops(&[(0.5, 0.2), (1.0, 1.0)]);

    #[test]
    fn each_curve_interpolates_its_points() {
        const CASES: &[(Easing, f32, f32)] = &[
            (HALVES, 0.0, 0.0),
            (HALVES, 0.25, 0.25),
            (HALVES, 1.0, 1.0),
            (HALVES, 2.0, 1.0),
            (HALVES, -1.0, 0.0),
            (Easing::Samples(&[0.0, 1.0, 0.0]), 0.75, 0.5),
            (Easing::Samples(&[0.7]), 0.5, 0.7),
            (LATE, 0.25, 0.2),
            (LATE, 0.75, 0.6),
            (Easing::Stops(&[]), 0.4, 0.4),
        ];
        for &(curve, t, expected) in CASES {
            let eased = curve.ease(t);
            assert!((eased - expected).abs() < 1e-6, "{curve:?} at {t}: {eased}");
        }
    }

    #[test]
    fn a_curve_runs_from_its_start_to_its_end_in_the_time_it_is_given() {
        const CASES: [(u64, f32); 5] = [(0, 0.0), (50, 0.2), (75, 0.6), (100, 1.0), (900, 1.0)];
        let lasts = Duration::from_millis(100);
        for (at, expected) in CASES {
            let eased = LATE.over(Duration::from_millis(at), lasts);
            assert!((eased - expected).abs() < 1e-6, "at {at}: {eased}");
        }
    }

    #[test]
    fn a_bezier_keeps_its_curve() {
        let curve = Easing::from(CubicBezier::LINEAR);
        assert!((curve.ease(0.4) - 0.4).abs() < 1e-5, "{curve:?}");
    }
}

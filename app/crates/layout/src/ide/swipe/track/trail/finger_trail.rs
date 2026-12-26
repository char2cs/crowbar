use std::collections::VecDeque;
use std::time::Duration;

#[derive(Debug, Clone, Default, PartialEq)]
pub struct FingerTrail {
    samples: VecDeque<(f64, f32)>,
}

const VELOCITY_WINDOW: f64 = 0.08;
const MS_PER_SECOND: f32 = 1000.0;

impl FingerTrail {
    pub fn advance(
        &mut self,
        delta: f32,
        at: f64,
    ) {
        let total = self.travelled() + delta;
        self.samples.push_back((at, total));
        while self.oldest_precedes(at - VELOCITY_WINDOW) {
            self.samples.pop_front();
        }
    }

    #[must_use]
    pub fn travelled(&self) -> f32 {
        self.samples.back().map_or(0.0, |(_, total)| *total)
    }

    #[must_use]
    pub fn velocity(
        &self,
        lifted: f64,
    ) -> f32 {
        let recent = |(at, _): &&(f64, f32)| lifted - at <= VELOCITY_WINDOW;
        let ends = (self.samples.iter().find(recent), self.samples.back());
        let (Some((then, from)), Some((now, to))) = ends else {
            return 0.0;
        };
        let elapsed = Duration::try_from_secs_f64(now - then).unwrap_or_default();
        if elapsed.is_zero() {
            return 0.0;
        }
        (to - from) / (elapsed.as_secs_f32() * MS_PER_SECOND)
    }

    pub(crate) fn signed(
        &self,
        sign: f32,
    ) -> Self {
        let flipped = |(at, total): &(f64, f32)| (*at, total * sign);
        Self {
            samples: self.samples.iter().map(flipped).collect(),
        }
    }

    fn oldest_precedes(
        &self,
        moment: f64,
    ) -> bool {
        self.samples.front().is_some_and(|(at, _)| *at < moment)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn trail(moves: &[(f32, f64)]) -> FingerTrail {
        let mut trail = FingerTrail::default();
        for (delta, at) in moves {
            trail.advance(*delta, *at);
        }
        trail
    }

    #[test]
    fn the_velocity_is_that_of_the_last_80_ms_before_the_lift() {
        let early_then_fast: &[(f32, f64)] =
            &[(500.0, 10.0), (1.0, 10.20), (20.0, 10.21), (20.0, 10.22)];
        let cases = [
            ("only the recent moves count", early_then_fast, 10.23, 2.0),
            (
                "fingers that rested before lifting",
                early_then_fast,
                10.5,
                0.0,
            ),
            ("one move has no speed", &[(30.0, 1.0)], 1.01, 0.0),
            ("no move at all", &[], 1.0, 0.0),
            ("backwards", &[(0.0, 1.0), (-15.0, 1.01)], 1.02, -1.5),
        ];
        for (name, moves, lifted, expected) in cases {
            let speed = trail(moves).velocity(lifted);
            assert!((speed - expected).abs() < 1e-3, "{name}: {speed}");
        }
    }

    #[test]
    fn travel_is_the_sum_of_every_move_and_flips_with_its_sign() {
        let walked = trail(&[(30.0, 1.0), (-10.0, 2.0), (5.0, 3.0)]);
        assert!((walked.travelled() - 25.0).abs() < 1e-6, "{walked:?}");
        let flipped = walked.signed(-1.0);
        assert!((flipped.travelled() + 25.0).abs() < 1e-6, "{flipped:?}");
    }
}

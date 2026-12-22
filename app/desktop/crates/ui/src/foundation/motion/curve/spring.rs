pub(crate) mod spring_tuning;

use std::time::{Duration, Instant};

use crate::foundation::motion::Motion;
use crate::foundation::motion::curve::easing::Easing;
use crate::foundation::motion::curve::spring::spring_tuning::SpringTuning;

const SUB_STEP: Duration = Duration::from_millis(4);
const LONGEST_FRAME: Duration = Duration::from_millis(64);
const REST_DISTANCE: f32 = 0.001;
const REST_SPEED: f32 = 0.02;

pub const SPRING: Easing = Easing::Stops(&[
    (0.0, 0.0),
    (0.1, 0.189),
    (0.2, 0.497),
    (0.3, 0.743),
    (0.4, 0.895),
    (0.5, 0.971),
    (0.6, 1.002),
    (0.73, 1.011),
    (1.0, 1.0),
]);

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Spring {
    value: f32,
    velocity: f32,
    target: f32,
    at: Option<Instant>,
    tuning: SpringTuning,
}

impl Spring {
    pub fn resting(
        value: f32,
        tuning: SpringTuning,
    ) -> Self {
        Self {
            value,
            velocity: 0.0,
            target: value,
            at: None,
            tuning,
        }
    }

    pub fn hold(
        &mut self,
        value: f32,
    ) {
        *self = Self::resting(value, self.tuning);
    }

    pub fn release(
        &mut self,
        (target, velocity): (f32, f32),
        now: Instant,
        motion: Motion,
    ) {
        if motion.is_reduced() {
            return self.hold(target);
        }
        (self.target, self.velocity, self.at) = (target, velocity, Some(now));
    }

    pub fn step(
        &mut self,
        now: Instant,
    ) -> f32 {
        let Some(at) = self.at else {
            return self.value;
        };
        let mut left = now.saturating_duration_since(at).min(LONGEST_FRAME);
        self.at = Some(now);
        while !left.is_zero() {
            let slice = left.min(SUB_STEP);
            self.advance(slice.as_secs_f32());
            left -= slice;
        }
        if self.has_settled() {
            self.hold(self.target);
        }
        self.value
    }

    pub fn value(&self) -> f32 {
        self.value
    }

    pub fn target(&self) -> f32 {
        self.target
    }

    pub fn is_running(&self) -> bool {
        self.at.is_some()
    }

    fn advance(
        &mut self,
        seconds: f32,
    ) {
        let SpringTuning {
            stiffness,
            damping,
            mass,
        } = self.tuning;
        let force = -stiffness * (self.value - self.target) - damping * self.velocity;
        self.velocity += force / mass * seconds;
        self.value += self.velocity * seconds;
    }

    fn has_settled(&self) -> bool {
        (self.value - self.target).abs() < REST_DISTANCE && self.velocity.abs() < REST_SPEED
    }
}

#[cfg(test)]
mod tests {
    use std::time::{Duration, Instant};

    use super::*;
    use crate::foundation::motion::Motion;

    const FRAME: Duration = Duration::from_millis(16);
    const FRAMES_TO_REST: u32 = 120;
    const TUNINGS: [SpringTuning; 2] = [
        SpringTuning {
            stiffness: 720.0,
            damping: 47.0,
            mass: 1.2,
        },
        SpringTuning {
            stiffness: 520.0,
            damping: 50.0,
            mass: 1.0,
        },
    ];

    fn released(
        release: (f32, f32),
        motion: Motion,
    ) -> (Spring, Instant) {
        let now = Instant::now();
        let mut spring = Spring::resting(0.0, TUNINGS[0]);
        spring.release(release, now, motion);
        (spring, now)
    }

    fn played(
        spring: &mut Spring,
        start: Instant,
        frames: u32,
    ) -> Vec<f32> {
        (1..=frames)
            .map(|frame| spring.step(start + FRAME * frame))
            .collect()
    }

    #[test]
    fn a_released_spring_reaches_its_target_and_stops() {
        let cases = TUNINGS
            .into_iter()
            .flat_map(|tuning| [(tuning, 1.0), (tuning, -3.0)]);
        for (tuning, target) in cases {
            let start = Instant::now();
            let mut spring = Spring::resting(0.0, tuning);
            spring.release((target, 0.0), start, Motion::default());
            assert!(spring.is_running());
            played(&mut spring, start, FRAMES_TO_REST);
            assert_eq!((spring.value(), spring.target()), (target, target));
            assert!(!spring.is_running(), "{tuning:?} to {target}");
        }
    }

    #[test]
    fn each_tuning_moves_at_its_own_pace() {
        let start = Instant::now();
        let [soft, firm] = TUNINGS.map(|tuning| {
            let mut spring = Spring::resting(0.0, tuning);
            spring.release((1.0, 0.0), start, Motion::default());
            spring.step(start + FRAME * 3)
        });
        assert!((soft - firm).abs() > 0.01, "{soft} and {firm}");
    }

    #[test]
    fn the_spring_overshoots_a_little_before_resting() {
        let (mut spring, start) = released((1.0, 0.0), Motion::default());
        let seen = played(&mut spring, start, FRAMES_TO_REST);
        let peak = seen.into_iter().fold(0.0, f32::max);
        assert!(peak > 1.0 && peak < 1.05, "{peak}");
    }

    #[test]
    fn the_release_velocity_carries_on_from_the_fingers() {
        const VELOCITIES: [f32; 3] = [-4.0, 0.0, 4.0];
        let [against, still, along] = VELOCITIES.map(|velocity| {
            let (mut spring, start) = released((1.0, velocity), Motion::default());
            spring.step(start + Duration::from_millis(4))
        });
        assert!(
            against < 0.0 && still > 0.0 && along > still,
            "{against} {still} {along}"
        );
        let (mut flung, start) = released((0.0, 4.0), Motion::default());
        assert!(flung.is_running());
        assert!(
            flung.step(start + FRAME) > 0.0,
            "it leaves its target first"
        );
        played(&mut flung, start + FRAME, FRAMES_TO_REST);
        assert_eq!(flung.value(), 0.0);
    }

    #[test]
    fn catching_it_mid_flight_takes_over_without_a_jump() {
        let (mut spring, start) = released((1.0, 6.0), Motion::default());
        let drawn = played(&mut spring, start, 3).pop().unwrap();
        assert!(drawn > 0.0 && drawn < 1.0, "{drawn}");
        spring.hold(spring.value());
        assert_eq!(spring.step(start + FRAME * 20), drawn);
        assert!(!spring.is_running());
        let again = start + FRAME * 20;
        spring.release((1.0, 0.0), again, Motion::default());
        let next = spring.step(again + Duration::from_millis(4));
        assert!(
            next > drawn && next - drawn < 0.02,
            "the old speed is gone: {next}"
        );
    }

    #[test]
    fn reversing_mid_flight_starts_from_the_current_value() {
        let (mut spring, start) = released((1.0, 0.0), Motion::default());
        let middle = played(&mut spring, start, 5).pop().unwrap();
        let turned = start + FRAME * 5;
        spring.release((0.0, 0.0), turned, Motion::default());
        assert_eq!(spring.step(turned), middle, "no jump");
        let next = spring.step(turned + FRAME);
        assert!(
            next < middle && next > middle - 0.2,
            "{next} after {middle}"
        );
        played(&mut spring, turned + FRAME, FRAMES_TO_REST);
        assert_eq!(spring.value(), 0.0);
    }

    #[test]
    fn a_stalled_frame_advances_no_further_than_the_longest_one() {
        let (mut stalled, start) = released((1.0, 0.0), Motion::default());
        let mut capped = stalled;
        let late = stalled.step(start + Duration::from_secs(10));
        assert_eq!(late, capped.step(start + Duration::from_millis(64)));
        assert!(stalled.is_running() && late < 1.0, "{late}");
    }

    #[test]
    fn reduced_motion_lands_at_once() {
        let (spring, _) = released((1.0, 4.0), Motion::reduced());
        assert_eq!(spring.value(), 1.0);
        assert!(!spring.is_running());
    }

    #[test]
    fn the_spring_follows_zens_stops() {
        const CASES: &[(f32, f32)] = &[
            (0.0, 0.0),
            (0.1, 0.189),
            (0.15, 0.343),
            (0.5, 0.971),
            (0.73, 1.011),
            (0.865, 1.0055),
            (1.0, 1.0),
        ];
        for &(t, expected) in CASES {
            let eased = SPRING.ease(t);
            assert!((eased - expected).abs() < 1e-5, "at {t}: {eased}");
        }
    }
}

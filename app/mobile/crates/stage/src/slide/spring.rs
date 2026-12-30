use std::f32::consts::TAU;
use std::time::Duration;

const PAGE_RESPONSE: f32 = 0.34;
pub const STRIP_STIFFNESS: f32 = 720.0;
pub const STRIP_DAMPING: f32 = 47.0;
pub const STRIP_MASS: f32 = 1.2;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Spring {
    Page,
    Strip,
}

impl Spring {
    pub(crate) fn after(
        self,
        elapsed: Duration,
        (distance, speed): (f32, f32),
    ) -> (f32, f32) {
        let seconds = elapsed.as_secs_f32();
        match self {
            Self::Page => without_swing(seconds, (distance, speed)),
            Self::Strip => with_swing(seconds, (distance, speed)),
        }
    }
}

fn without_swing(
    seconds: f32,
    (distance, speed): (f32, f32),
) -> (f32, f32) {
    let pace = TAU / PAGE_RESPONSE;
    let left = (-pace * seconds).exp();
    let drive = pace.mul_add(distance, speed);
    let moved = drive.mul_add(seconds, distance) * left;
    (moved, (pace * drive).mul_add(-seconds, speed) * left)
}

fn with_swing(
    seconds: f32,
    (distance, speed): (f32, f32),
) -> (f32, f32) {
    let decay = STRIP_DAMPING / (2.0 * STRIP_MASS);
    let swing = (STRIP_STIFFNESS / STRIP_MASS - decay * decay).sqrt();
    let left = (-decay * seconds).exp();
    let (sine, cosine) = (swing * seconds).sin_cos();
    let push = decay.mul_add(distance, speed) / swing;
    let moved = distance.mul_add(cosine, push * sine);
    let turned = decay.mul_add(push, swing * distance);
    (left * moved, left * speed.mul_add(cosine, -turned * sine))
}

#[cfg(test)]
mod tests {
    use super::*;

    const SPRINGS: [Spring; 2] = [Spring::Page, Spring::Strip];

    fn farthest_past_rest(spring: Spring) -> f32 {
        (0..200)
            .map(|step| spring.after(Duration::from_millis(step * 5), (-1.0, 0.0)).0)
            .fold(-1.0, f32::max)
    }

    #[test]
    fn a_spring_starts_where_it_was_with_the_speed_it_had() {
        for (spring, start) in SPRINGS.into_iter().zip([(-1.0, 4.0), (0.3, -2.0)]) {
            assert_eq!(spring.after(Duration::ZERO, start), start, "{spring:?}");
        }
    }

    #[test]
    fn two_steps_lead_to_the_same_place_as_one() {
        for spring in SPRINGS.into_iter().chain(SPRINGS) {
            let half = Duration::from_millis(40);
            let halfway = spring.after(half, (-1.0, 3.0));
            let (twice, once) = (
                spring.after(half, halfway),
                spring.after(half * 2, (-1.0, 3.0)),
            );
            let apart = (twice.0 - once.0).abs() + (twice.1 - once.1).abs();
            assert!(apart < 1e-3, "{spring:?}: {twice:?} and {once:?}");
        }
    }

    #[test]
    fn only_the_strip_swings_a_little_past_its_rest_as_on_the_desktop() {
        assert!(farthest_past_rest(Spring::Page) <= 0.0);
        let past = farthest_past_rest(Spring::Strip);
        assert!(past > 0.0 && past < 0.05, "{past}");
    }

    #[test]
    fn a_page_is_nearly_there_after_a_third_of_a_second() {
        let cases = [(100, 0.3, 0.5), (340, 0.005, 0.02), (1000, 0.0, 1e-4)];
        for (milliseconds, least, most) in cases {
            let (left, _) = Spring::Page.after(Duration::from_millis(milliseconds), (1.0, 0.0));
            assert!((least..most).contains(&left), "{left} after {milliseconds}");
        }
    }
}

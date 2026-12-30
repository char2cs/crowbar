pub(crate) mod arrival;
pub(crate) mod flight;
pub(crate) mod held;
pub(crate) mod motion;
pub(crate) mod spring;
pub(crate) mod track;
pub(crate) mod ways;

use std::time::Instant;

use crate::slide::arrival::Arrival;
use crate::slide::flight::Flight;
use crate::slide::held::Held;
use crate::slide::motion::Motion;
use crate::slide::spring::Spring;
use crate::slide::track::Track;
use crate::slide::ways::Ways;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Slide {
    spring: Spring,
    target: f32,
    held: Option<Held>,
    flight: Option<Flight>,
}

impl Slide {
    #[must_use]
    pub fn resting(
        target: f32,
        spring: Spring,
    ) -> Self {
        Self {
            spring,
            target,
            held: None,
            flight: None,
        }
    }

    #[must_use]
    pub fn target(&self) -> f32 {
        self.target
    }

    #[must_use]
    pub fn position(
        &self,
        now: Instant,
    ) -> f32 {
        self.state(now).0
    }

    pub(crate) fn speed(
        &self,
        now: Instant,
    ) -> f32 {
        self.state(now).1
    }

    #[must_use]
    pub fn is_moving(
        &self,
        now: Instant,
    ) -> bool {
        self.held.is_some() || self.flight.and_then(|flight| flight.at(now)).is_some()
    }

    pub fn go(
        &mut self,
        target: f32,
        now: Instant,
        motion: Motion,
    ) {
        let from = self.state(now);
        let arrival = Arrival::Turns;
        self.flight = self.flight_to(target, (from, now), arrival).under(motion);
        (self.target, self.held) = (target, None);
    }

    pub fn hold(
        &mut self,
        track: Track,
        now: Instant,
    ) {
        self.held = Some(Held::at(track, self.position(now)));
        self.flight = None;
    }

    pub fn follow(
        &mut self,
        travelled: f32,
    ) {
        self.held = self.held.map(|held| held.moved_to(travelled));
    }

    pub(crate) fn measure_with(
        &mut self,
        ways: Ways,
    ) {
        self.held = self.held.map(|held| held.measured_with(ways));
    }

    pub fn release(
        &mut self,
        speed: f32,
        now: Instant,
        motion: Motion,
    ) {
        let Some(held) = self.held else {
            return;
        };
        let position = held.position();
        let speed = speed / held.track.ways.length_ahead(position, speed);
        let arrival = match self.spring {
            Spring::Page => Arrival::Stops,
            Spring::Strip => Arrival::Turns,
        };
        let landing = held.track.landing(position, speed);
        let from = ((position, speed), now);
        self.flight = self.flight_to(landing, from, arrival).under(motion);
        (self.target, self.held) = (landing, None);
    }

    fn flight_to(
        &self,
        target: f32,
        (from, since): ((f32, f32), Instant),
        arrival: Arrival,
    ) -> Flight {
        Flight {
            spring: self.spring,
            since,
            from,
            target,
            arrival,
        }
    }

    fn state(
        &self,
        now: Instant,
    ) -> (f32, f32) {
        let held = self.held.map(|held| (held.position(), 0.0));
        held.or_else(|| self.flight.and_then(|flight| flight.at(now)))
            .unwrap_or((self.target, 0.0))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    const WAY: Ways = Ways::alike(100.0);
    const HALFWAY: Duration = Duration::from_millis(60);
    const AT_REST: Duration = Duration::from_secs(3);

    fn flying() -> (Slide, Instant) {
        let start = Instant::now();
        let mut slide = Slide::resting(0.0, Spring::Page);
        slide.go(1.0, start, Motion::Full);
        (slide, start + HALFWAY)
    }

    #[test]
    fn another_target_changes_neither_position_nor_speed() {
        const CASES: [f32; 3] = [0.0, 1.0, 3.0];
        let (slide, now) = flying();
        let before = (slide.position(now), slide.speed(now));
        assert!(before.0 > 0.1 && before.1 > 1.0, "{before:?}");
        for target in CASES {
            let mut turned = slide;
            turned.go(target, now, Motion::Full);
            let (position, speed) = (turned.position(now), turned.speed(now));
            let apart = (position - before.0).abs().max((speed - before.1).abs());
            assert!(apart < 1e-5, "{position} at {speed} to {target}");
            assert_eq!(turned.position(now + AT_REST), target);
            assert!(!turned.is_moving(now + AT_REST), "to {target}");
        }
    }

    #[test]
    fn a_caught_slide_goes_on_from_where_it_was() {
        let (mut slide, now) = flying();
        let caught = slide.position(now);
        slide.hold(Track::between((0.0, 1.0), WAY), now);
        let waits = slide.position(now + AT_REST);
        assert!((waits - caught).abs() < 1e-6, "it waits in the hand");
        slide.follow(-10.0);
        let pulled = slide.position(now);
        assert!((pulled - (caught - 0.1)).abs() < 1e-6, "{pulled}");
        slide.release(-300.0, now, Motion::Full);
        assert_eq!((slide.position(now), slide.speed(now)), (pulled, -3.0));
        assert_eq!(slide.target(), 0.0);
    }

    #[test]
    fn a_strip_caught_past_its_end_does_not_jump() {
        let start = Instant::now();
        let mut strip = Slide::resting(0.0, Spring::Strip);
        strip.go(1.0, start, Motion::Full);
        let past = (0..100).map(|step| start + Duration::from_millis(step * 5));
        let now = past.into_iter().find(|now| strip.position(*now) > 1.005);
        let now = now.expect("the strip swings past its end");
        let before = strip.position(now);
        let give = (0.0, 0.12);
        let limits = Track::between((0.0, 1.0), WAY);
        strip.hold(Track { give, ..limits }, now);
        assert!((strip.position(now) - before).abs() < 1e-5);
    }

    #[test]
    fn with_reduced_motion_it_is_there_at_once() {
        let (mut slide, now) = flying();
        slide.go(2.0, now, Motion::Reduced);
        assert_eq!((slide.position(now), slide.is_moving(now)), (2.0, false));
        slide.hold(Track::between((1.0, 2.0), WAY), now);
        slide.follow(-70.0);
        slide.release(0.0, now, Motion::Reduced);
        assert_eq!((slide.position(now), slide.is_moving(now)), (1.0, false));
    }

    #[test]
    fn letting_go_of_nothing_changes_nothing() {
        let now = Instant::now();
        let resting = Slide::resting(1.0, Spring::Page);
        let mut slide = resting;
        slide.follow(0.5);
        slide.release(4.0, now, Motion::Full);
        assert_eq!(slide, resting);
    }

    #[test]
    fn it_rests_only_when_nothing_moves_it() {
        let (mut slide, now) = flying();
        assert!(slide.is_moving(now));
        slide.hold(Track::between((0.0, 1.0), WAY), now);
        assert!(slide.is_moving(now + AT_REST), "a hand holds it");
    }
}

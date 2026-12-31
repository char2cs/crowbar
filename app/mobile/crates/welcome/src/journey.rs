pub(crate) mod clock;
pub(crate) mod pose;
pub(crate) mod step;
mod stillness;
mod turning;

use std::time::Instant;

use stage::{Slide, Spring};

use crate::journey::clock::Clock;
use crate::journey::pose::Pose;
use crate::journey::step::Step;

const SHUT: f32 = 0.0;
const OPEN: f32 = 1.0;

#[derive(Debug, Clone)]
pub(crate) struct Journey {
    path: Vec<Step>,
    at: usize,
    page: Slide,
    pub(crate) lock: Slide,
    pub(crate) open: Slide,
    pub(crate) land: Slide,
}

impl Journey {
    pub(crate) fn begin(
        first: Step,
        open: f32,
    ) -> Self {
        let resting = |at| Slide::resting(at, Spring::Page);
        Self {
            path: vec![first],
            at: 0,
            page: resting(SHUT),
            lock: resting(SHUT),
            open: resting(open),
            land: resting(SHUT),
        }
    }

    pub(crate) fn step(&self) -> Step {
        self.path.get(self.at).copied().unwrap_or(Step::Welcome)
    }

    pub(crate) fn is_at_start(&self) -> bool {
        self.at == 0
    }

    pub(crate) fn steps(&self) -> &[Step] {
        &self.path
    }

    pub(crate) fn go_to(
        &mut self,
        step: Step,
        clock: Clock,
    ) {
        let known = self.path.iter().take(self.at + 1);
        let before = known.clone().position(|passed| *passed == step);
        if let Some(before) = before {
            return self.turn_to(before, clock);
        }
        self.path.truncate(self.at + 1);
        self.path.push(step);
        self.turn_to(self.at + 1, clock);
    }

    pub(crate) fn go_back(
        &mut self,
        clock: Clock,
    ) {
        self.turn_to(self.at.saturating_sub(1), clock);
    }

    fn turn_to(
        &mut self,
        at: usize,
        (now, motion): Clock,
    ) {
        self.at = at;
        self.page.go(stop_of(at), now, motion);
    }

    pub(crate) fn pose(
        &self,
        now: Instant,
    ) -> Pose {
        let last = stop_of(self.path.len() - 1);
        let page = self.page.position(now).clamp(SHUT, last);
        let (before, after) = self.neighbours(page);
        Pose {
            page,
            before,
            after,
            lock: self.lock.position(now).clamp(SHUT, OPEN),
            open: self.open.position(now).clamp(SHUT, OPEN),
            land: self.land.position(now).clamp(SHUT, OPEN),
        }
    }

    fn neighbours(
        &self,
        page: f32,
    ) -> (Step, Step) {
        let passed = self.path.iter().enumerate();
        let reached = passed.rev().find(|(at, _)| stop_of(*at) <= page);
        let (at, before) = reached.unwrap_or((0, &Step::Welcome));
        (*before, *self.path.get(at + 1).unwrap_or(before))
    }
}

pub(crate) fn stop_of(at: usize) -> f32 {
    u16::try_from(at).map_or(f32::from(u16::MAX), f32::from)
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use stage::Motion;

    use super::*;

    const LATER: Duration = Duration::from_secs(5);
    const A_MOMENT: Duration = Duration::from_millis(60);

    fn walked(steps: &[Step]) -> (Journey, Instant) {
        let mut journey = Journey::begin(Step::Welcome, OPEN);
        let mut now = Instant::now();
        for step in steps {
            journey.go_to(*step, (now, Motion::Full));
            now += LATER;
            journey.settle(now);
        }
        (journey, now)
    }

    #[test]
    fn a_step_that_was_passed_is_gone_back_to_and_what_came_after_is_forgotten() {
        let (mut journey, now) = walked(&[Step::Scan, Step::Address, Step::Print]);
        journey.go_to(Step::Scan, (now, Motion::Full));
        assert_eq!(journey.step(), Step::Scan);
        assert_eq!(journey.steps().len(), 4, "they are still seen leaving");
        journey.settle(now + LATER);
        assert_eq!(journey.steps(), [Step::Welcome, Step::Scan]);
    }

    #[test]
    fn half_way_the_page_stands_between_its_neighbours() {
        let (mut journey, now) = walked(&[Step::Scan]);
        journey.go_to(Step::Address, (now, Motion::Full));
        let pose = journey.pose(now + A_MOMENT);
        assert!(pose.page > 1.0 && pose.page < 2.0, "{pose:?}");
        assert_eq!((pose.before, pose.after), (Step::Scan, Step::Address));
    }
}

pub(super) mod overview_grip;
pub(super) mod overview_stance;
pub(super) mod overview_step;
pub(super) mod overview_trail;

use std::time::Instant;

use crate::session::switcher::swipe::overview_gesture::overview_grip::OverviewGrip;
use crate::session::switcher::swipe::overview_gesture::overview_stance::OverviewStance;
use crate::session::switcher::swipe::overview_gesture::overview_step::OverviewStep;
use crate::session::switcher::swipe::space_swipe::swipe_sample::SwipeSample;

#[derive(Debug, Default)]
pub struct OverviewGesture {
    armed: bool,
    swallowing: bool,
    seen: Option<Instant>,
    grip: Option<OverviewGrip>,
}

impl OverviewGesture {
    pub fn is_tracking(&self) -> bool {
        self.grip.is_some()
    }

    pub fn feed(
        &mut self,
        sample: SwipeSample,
        stance: OverviewStance,
        now: Instant,
    ) -> OverviewStep {
        match sample {
            SwipeSample::Began { dx, dy } => self.began((dx, dy), stance, now),
            SwipeSample::Moved { dx, dy } => self.moved((dx, dy), stance, now),
            SwipeSample::Ended => self.release(|grip| grip.lift(now)),
            SwipeSample::Cancelled => self.release(OverviewGrip::revert),
        }
    }

    fn began(
        &mut self,
        delta: (f32, f32),
        stance: OverviewStance,
        now: Instant,
    ) -> OverviewStep {
        (self.swallowing, self.seen) = (false, Some(now));
        match &mut self.grip {
            Some(grip) => grip.regrab(now),
            None => self.grip = OverviewGrip::of(stance, now).filter(|_| in_flight(stance)),
        }
        self.armed = self.grip.is_none();
        if is_still(delta) {
            return self
                .grip
                .as_ref()
                .map_or(OverviewStep::Pass, OverviewGrip::step);
        }
        self.moved(delta, stance, now)
    }

    fn moved(
        &mut self,
        delta: (f32, f32),
        stance: OverviewStance,
        now: Instant,
    ) -> OverviewStep {
        let before = self.seen.replace(now).unwrap_or(now);
        if let Some(grip) = self.grip.take() {
            return self.dragged(grip, delta, now);
        }
        if !self.armed || is_still(delta) {
            return self.idle();
        }
        self.armed = false;
        let refusal = refusal(delta, stance);
        self.swallowing = refusal == Some(OverviewStep::Swallow);
        let grip = OverviewGrip::of(stance, before).filter(|_| refusal.is_none());
        let Some(grip) = grip else {
            return refusal.unwrap_or(OverviewStep::Pass);
        };
        self.dragged(grip, delta, now)
    }

    fn dragged(
        &mut self,
        mut grip: OverviewGrip,
        delta: (f32, f32),
        now: Instant,
    ) -> OverviewStep {
        if grip.is_undecided() && is_still(delta) {
            self.armed = true;
            return grip.revert();
        }
        let step = grip.drag(delta, now);
        self.grip = Some(grip);
        step
    }

    fn release(
        &mut self,
        settle: impl FnOnce(&OverviewGrip) -> OverviewStep,
    ) -> OverviewStep {
        self.armed = false;
        let Some(grip) = self.grip.take() else {
            return self.idle();
        };
        self.swallowing = true;
        settle(&grip)
    }

    fn idle(&self) -> OverviewStep {
        if self.swallowing {
            return OverviewStep::Swallow;
        }
        OverviewStep::Pass
    }
}

fn refusal(
    (dx, dy): (f32, f32),
    stance: OverviewStance,
) -> Option<OverviewStep> {
    let sideways = dx.abs() > dy.abs();
    match stance {
        OverviewStance::AtTop(_) if sideways || dy < 0.0 => Some(OverviewStep::Pass),
        OverviewStance::Open(_) if !sideways => Some(OverviewStep::Pass),
        OverviewStance::AtEnd(_) if !sideways && dy > 0.0 => Some(OverviewStep::Pass),
        OverviewStance::Open(side) | OverviewStance::AtEnd(side)
            if sideways && dx * side.growth_sign() > 0.0 =>
        {
            Some(OverviewStep::Swallow)
        },
        _ => None,
    }
}

fn is_still((dx, dy): (f32, f32)) -> bool {
    dx.abs() + dy.abs() <= 0.0
}

fn in_flight(stance: OverviewStance) -> bool {
    matches!(
        stance,
        OverviewStance::Opening { .. } | OverviewStance::Closing { .. }
    )
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;
    use crate::view::DockSide;

    use OverviewStance::{AtTop, Scrolled};
    use SwipeSample::{Cancelled, Ended};

    const FRAME: Duration = Duration::from_millis(16);
    const TOP: OverviewStance = AtTop(DockSide::Left);
    const OPEN: OverviewStance = OverviewStance::Open(DockSide::Left);
    const AT_END: OverviewStance = OverviewStance::AtEnd(DockSide::Left);
    const OPENING: OverviewStance = OverviewStance::Opening {
        side: DockSide::Left,
        progress: 0.4,
    };
    const CLOSING: OverviewStance = OverviewStance::Closing {
        side: DockSide::Left,
        progress: 0.5,
    };
    const PASS: OverviewStep = OverviewStep::Pass;
    const SWALLOW: OverviewStep = OverviewStep::Swallow;
    const SHOW_AT_REST: OverviewStep = OverviewStep::Show { velocity: 0.0 };
    const HIDE_AT_REST: OverviewStep = OverviewStep::Hide { velocity: 0.0 };

    const fn began() -> SwipeSample {
        SwipeSample::Began { dx: 0.0, dy: 0.0 }
    }

    const fn moved(
        dx: f32,
        dy: f32,
    ) -> SwipeSample {
        SwipeSample::Moved { dx, dy }
    }

    const fn shut(progress: f32) -> OverviewStep {
        OverviewStep::Shut { progress }
    }

    const fn caught_opening(progress: f32) -> OverviewStep {
        OverviewStep::Pull { progress, dip: 0.0 }
    }

    fn play(
        gesture: &mut OverviewGesture,
        start: Instant,
        samples: &[(SwipeSample, OverviewStance)],
    ) -> Vec<OverviewStep> {
        let mut now = start;
        samples
            .iter()
            .map(|&(sample, stance)| {
                now += FRAME;
                gesture.feed(sample, stance, now)
            })
            .collect()
    }

    fn last_of(
        stance: OverviewStance,
        samples: &[SwipeSample],
    ) -> (OverviewGesture, OverviewStep) {
        let mut gesture = OverviewGesture::default();
        let fed: Vec<_> = samples.iter().map(|&sample| (sample, stance)).collect();
        let step = play(&mut gesture, Instant::now(), &fed).pop().unwrap();
        (gesture, step)
    }

    fn velocity_of(step: OverviewStep) -> f32 {
        match step {
            OverviewStep::Show { velocity } | OverviewStep::Hide { velocity } => velocity,
            other => panic!("{other:?} did not settle"),
        }
    }

    type Case = (
        &'static str,
        OverviewStance,
        &'static [SwipeSample],
        OverviewStep,
    );

    const LOCKS: &[Case] = &[
        (
            "a scrolled tree",
            Scrolled,
            &[began(), moved(0.0, 40.0)],
            PASS,
        ),
        ("upwards", TOP, &[began(), moved(0.0, -40.0)], PASS),
        ("sideways", TOP, &[began(), moved(-40.0, 3.0)], PASS),
        ("no start", TOP, &[moved(0.0, 40.0)], PASS),
        (
            "inward while open",
            OPEN,
            &[began(), moved(40.0, 0.0)],
            SWALLOW,
        ),
        (
            "outward after inward",
            OPEN,
            &[began(), moved(10.0, 0.0), moved(-80.0, 0.0)],
            SWALLOW,
        ),
        (
            "scrolling while open",
            OPEN,
            &[began(), moved(0.0, -40.0)],
            PASS,
        ),
        (
            "locked vertical while open",
            OPEN,
            &[began(), moved(0.0, -40.0), moved(-80.0, 0.0)],
            PASS,
        ),
        (
            "outward on the left",
            OPEN,
            &[began(), moved(-25.0, 0.0)],
            shut(0.9),
        ),
        (
            "outward on the right",
            OverviewStance::Open(DockSide::Right),
            &[began(), moved(25.0, 0.0)],
            shut(0.9),
        ),
        (
            "a start that already moves",
            OPEN,
            &[SwipeSample::Began { dx: -25.0, dy: 0.0 }],
            shut(0.9),
        ),
        (
            "up at the end",
            AT_END,
            &[began(), moved(0.0, -25.0)],
            shut(0.9),
        ),
        (
            "up at the end, slanting inward",
            AT_END,
            &[began(), moved(10.0, -25.0)],
            shut(0.9),
        ),
        (
            "down at the end",
            AT_END,
            &[began(), moved(0.0, 40.0), moved(0.0, -90.0)],
            PASS,
        ),
        (
            "outward at the end",
            AT_END,
            &[began(), moved(-25.0, 0.0)],
            shut(0.9),
        ),
        (
            "inward at the end",
            AT_END,
            &[began(), moved(40.0, 0.0)],
            SWALLOW,
        ),
        ("landing on rest", TOP, &[began()], PASS),
        ("landing on a closing view", CLOSING, &[began()], shut(0.5)),
        (
            "landing on an opening view",
            OPENING,
            &[began()],
            caught_opening(0.4),
        ),
        (
            "landing twice, as a rest then a start",
            CLOSING,
            &[began(), began(), moved(62.5, 0.0)],
            shut(0.75),
        ),
        (
            "a touch lifting without a scroll",
            CLOSING,
            &[began(), moved(0.0, 0.0)],
            HIDE_AT_REST,
        ),
        (
            "and scrolling after all",
            CLOSING,
            &[began(), moved(0.0, 0.0), moved(62.5, 0.0)],
            shut(0.75),
        ),
        (
            "cancelled pull",
            TOP,
            &[began(), moved(0.0, 90.0), Cancelled],
            HIDE_AT_REST,
        ),
        (
            "cancelled shut",
            OPEN,
            &[began(), moved(-90.0, 0.0), Cancelled],
            SHOW_AT_REST,
        ),
        (
            "cancelled catch",
            CLOSING,
            &[began(), Cancelled],
            HIDE_AT_REST,
        ),
        ("nothing to cancel", TOP, &[began(), Cancelled], PASS),
        (
            "momentum ending",
            TOP,
            &[began(), moved(0.0, 90.0), Ended, Ended],
            SWALLOW,
        ),
        (
            "until the next start",
            TOP,
            &[began(), moved(0.0, 90.0), Ended, began(), moved(0.0, -9.0)],
            PASS,
        ),
    ];

    #[test]
    fn each_gesture_ends_in_its_step() {
        for &(name, stance, samples, wanted) in LOCKS {
            let (_, step) = last_of(stance, samples);
            assert_eq!(step, wanted, "{name}");
        }
    }

    #[test]
    fn only_a_pull_from_the_top_opens() {
        let (gesture, step) = last_of(TOP, &[began(), moved(0.0, 25.0)]);
        let OverviewStep::Pull { progress, dip } = step else {
            panic!("{step:?} is no pull");
        };
        assert!(
            (progress - 0.1).abs() < f32::EPSILON && dip > 0.0,
            "{step:?}"
        );
        assert!(gesture.is_tracking());
    }

    #[test]
    fn momentum_that_reaches_the_top_does_not_open() {
        let mut gesture = OverviewGesture::default();
        let samples = [
            (began(), Scrolled),
            (moved(0.0, 40.0), Scrolled),
            (moved(0.0, 40.0), TOP),
            (Ended, TOP),
            (moved(0.0, 40.0), TOP),
        ];
        let steps = play(&mut gesture, Instant::now(), &samples);
        assert_eq!(steps, [PASS; 5]);
        assert!(!gesture.is_tracking());
    }

    #[test]
    fn a_scroll_that_arrives_at_the_end_does_not_close() {
        let mut gesture = OverviewGesture::default();
        let samples = [
            (began(), OPEN),
            (moved(0.0, -40.0), OPEN),
            (moved(0.0, -40.0), AT_END),
            (Ended, AT_END),
            (moved(0.0, -40.0), AT_END),
        ];
        let steps = play(&mut gesture, Instant::now(), &samples);
        assert_eq!(steps, [PASS; 5]);
        assert!(!gesture.is_tracking());
    }

    #[test]
    fn momentum_after_the_lift_neither_moves_nor_restarts_it() {
        let (gesture, step) = last_of(TOP, &[began(), moved(0.0, 90.0), Ended, moved(0.0, 90.0)]);
        assert_eq!(step, SWALLOW);
        assert!(!gesture.is_tracking());
    }

    #[test]
    fn the_lift_reports_the_speed_of_the_fingers() {
        type Flung = (OverviewStance, SwipeSample, f32);
        const CASES: &[Flung] = &[
            (TOP, moved(0.0, 20.0), 5.0),
            (OPEN, moved(-20.0, 0.0), -5.0),
            (CLOSING, moved(20.0, 0.0), 5.0),
        ];
        for &(stance, drag, wanted) in CASES {
            let (_, step) = last_of(stance, &[began(), drag, drag, drag, Ended]);
            let velocity = velocity_of(step);
            assert!((velocity - wanted).abs() < 0.1, "{stance:?}: {velocity}");
        }
    }

    #[test]
    fn a_landing_on_a_held_view_takes_it_from_where_it_is() {
        let mut gesture = OverviewGesture::default();
        let samples = [
            (began(), OPEN),
            (moved(-50.0, 0.0), OPEN),
            (began(), OPEN),
            (moved(-25.0, 0.0), OPEN),
        ];
        let steps = play(&mut gesture, Instant::now(), &samples);
        assert_eq!(steps, [PASS, shut(0.8), shut(0.8), shut(0.7)]);
    }
}

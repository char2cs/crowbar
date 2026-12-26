use std::time::Instant;

use crate::session::switcher::swipe::overview_gesture::overview_stance::OverviewStance;
use crate::session::switcher::swipe::overview_gesture::overview_step::OverviewStep;
use crate::session::switcher::swipe::overview_gesture::overview_trail::OverviewTrail;
use crate::view::DockSide;

const FULL_TRAVEL: f32 = 250.0;
const COMMIT_PROGRESS: f32 = 0.25;
const FLICK_PROGRESS: f32 = 0.08;
const FLICK_STEP: f32 = 32.0;
const BAND_REACH: f32 = 0.2;
const BAND_RATE: f32 = 0.4;
const DIP_REACH: f32 = 26.0;
const DIP_TRAVEL: f32 = 90.0;
const HIDDEN: f32 = 0.0;
const SHOWN: f32 = 1.0;

#[derive(Debug)]
pub(super) struct OverviewGrip {
    side: DockSide,
    axis: Option<(f32, f32)>,
    from: f32,
    reach: f32,
    heading: f32,
    limit: f32,
    dip_reach: f32,
    shutting: bool,
    last: f32,
    trail: OverviewTrail,
}

impl OverviewGrip {
    pub(super) fn of(
        stance: OverviewStance,
        at: Instant,
    ) -> Option<Self> {
        let (side, from, heading) = match stance {
            OverviewStance::Scrolled => return None,
            OverviewStance::AtTop(side) => (side, HIDDEN, HIDDEN),
            OverviewStance::Open(side) | OverviewStance::AtEnd(side) => (side, SHOWN, SHOWN),
            OverviewStance::Opening { side, progress } => (side, progress, SHOWN),
            OverviewStance::Closing { side, progress } => (side, progress, HIDDEN),
        };
        let rests_open = matches!(stance, OverviewStance::Open(_) | OverviewStance::AtEnd(_));
        let (limit, dip_reach) = match stance {
            OverviewStance::AtTop(_) => (f32::INFINITY, DIP_REACH),
            OverviewStance::Open(_) | OverviewStance::AtEnd(_) => (SHOWN, 0.0),
            _ => (f32::INFINITY, 0.0),
        };
        Some(Self {
            side,
            axis: None,
            from,
            reach: from,
            heading,
            limit,
            dip_reach,
            shutting: rests_open || matches!(stance, OverviewStance::Closing { .. }),
            last: 0.0,
            trail: OverviewTrail::starting(at, from),
        })
    }

    pub(super) fn is_undecided(&self) -> bool {
        self.axis.is_none()
    }

    pub(super) fn regrab(
        &mut self,
        at: Instant,
    ) {
        (self.axis, self.last) = (None, 0.0);
        self.trail = OverviewTrail::starting(at, self.progress());
    }

    pub(super) fn drag(
        &mut self,
        (dx, dy): (f32, f32),
        at: Instant,
    ) -> OverviewStep {
        let side = self.side;
        let (across, down) = *self.axis.get_or_insert_with(|| axis_of(side, (dx, dy)));
        let step = dx * across + dy * down;
        let floor = self.from.min(HIDDEN);
        self.reach = (self.reach + step / FULL_TRAVEL).clamp(floor, self.limit);
        self.last = Some(step)
            .filter(|step| step.abs() > 0.0)
            .unwrap_or(self.last);
        self.trail.push(at, self.progress());
        self.step()
    }

    pub(super) fn step(&self) -> OverviewStep {
        let progress = self.progress();
        if self.shutting {
            return OverviewStep::Shut { progress };
        }
        let travel = self.reach.max(HIDDEN) * FULL_TRAVEL;
        let dip = self.dip_reach * (1.0 - (-travel / DIP_TRAVEL).exp());
        OverviewStep::Pull { progress, dip }
    }

    pub(super) fn lift(
        &self,
        at: Instant,
    ) -> OverviewStep {
        let opposite = SHOWN - self.heading;
        let away = opposite - self.heading;
        let moved = (self.reach - self.from) * away;
        let flicked = moved > FLICK_PROGRESS && self.last * away > FLICK_STEP;
        let arrived = moved > 0.0 && (self.reach - opposite) * away >= 0.0;
        let velocity = self.trail.velocity(at);
        let turns = moved >= COMMIT_PROGRESS || flicked || arrived;
        if turns {
            return settled(opposite, velocity);
        }
        settled(self.heading, velocity)
    }

    pub(super) fn revert(&self) -> OverviewStep {
        settled(self.heading, 0.0)
    }

    fn progress(&self) -> f32 {
        let ceiling = self.from.max(SHOWN);
        let past = (self.reach - ceiling).max(0.0);
        self.reach.min(ceiling) + BAND_REACH * (1.0 - (-past * BAND_RATE).exp())
    }
}

fn axis_of(
    side: DockSide,
    (dx, dy): (f32, f32),
) -> (f32, f32) {
    if dx.abs() > dy.abs() {
        return (side.growth_sign(), 0.0);
    }
    (0.0, 1.0)
}

fn settled(
    rest: f32,
    velocity: f32,
) -> OverviewStep {
    if rest > HIDDEN {
        return OverviewStep::Show { velocity };
    }
    OverviewStep::Hide { velocity }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    const FRAME: Duration = Duration::from_millis(16);
    const LEFT: DockSide = DockSide::Left;
    const RIGHT: DockSide = DockSide::Right;

    type Case = (&'static str, OverviewStance, &'static [(f32, f32)], bool);

    const fn opening(progress: f32) -> OverviewStance {
        OverviewStance::Opening {
            side: LEFT,
            progress,
        }
    }

    const fn closing(progress: f32) -> OverviewStance {
        OverviewStance::Closing {
            side: LEFT,
            progress,
        }
    }

    const LIFTS: &[Case] = &[
        (
            "a quarter pulled",
            OverviewStance::AtTop(LEFT),
            &[(0.0, 62.5)],
            true,
        ),
        (
            "short of it",
            OverviewStance::AtTop(LEFT),
            &[(0.0, 15.0), (0.0, 15.0), (0.0, 15.0)],
            false,
        ),
        ("a flick", OverviewStance::AtTop(LEFT), &[(0.0, 40.0)], true),
        (
            "a quarter shut",
            OverviewStance::Open(LEFT),
            &[(-62.5, 0.0)],
            false,
        ),
        (
            "short of shutting",
            OverviewStance::Open(LEFT),
            &[(-15.0, 0.0), (-15.0, 0.0)],
            true,
        ),
        (
            "a flick shut",
            OverviewStance::Open(RIGHT),
            &[(40.0, 0.0)],
            false,
        ),
        (
            "a quarter shut upwards",
            OverviewStance::AtEnd(LEFT),
            &[(0.0, -62.5)],
            false,
        ),
        (
            "short of shutting upwards",
            OverviewStance::AtEnd(LEFT),
            &[(0.0, -15.0), (0.0, -15.0)],
            true,
        ),
        (
            "a flick shut upwards",
            OverviewStance::AtEnd(RIGHT),
            &[(0.0, -40.0)],
            false,
        ),
        ("opening, left alone", opening(0.4), &[], true),
        ("closing, left alone", closing(0.6), &[], false),
        ("opening from nothing", opening(0.0), &[], true),
        (
            "opening, dragged back",
            opening(0.4),
            &[(-70.0, 0.0)],
            false,
        ),
        ("opening, nudged back", opening(0.4), &[(-30.0, 0.0)], true),
        ("closing, dragged back", closing(0.6), &[(0.0, 70.0)], true),
        ("closing, nudged back", closing(0.6), &[(25.0, 0.0)], false),
        ("closing, flicked back", closing(0.6), &[(40.0, 0.0)], true),
        (
            "opening, dragged all the way shut",
            opening(0.1),
            &[(-13.0, 0.0), (-13.0, 0.0)],
            false,
        ),
    ];

    fn dragged(
        stance: OverviewStance,
        deltas: &[(f32, f32)],
    ) -> (OverviewGrip, Instant, Vec<OverviewStep>) {
        let mut now = Instant::now();
        let mut grip = OverviewGrip::of(stance, now).unwrap();
        let steps = deltas
            .iter()
            .map(|&delta| {
                now += FRAME;
                grip.drag(delta, now)
            })
            .collect();
        (grip, now, steps)
    }

    fn drawn(step: OverviewStep) -> (f32, f32) {
        match step {
            OverviewStep::Pull { progress, dip } => (progress, dip),
            OverviewStep::Shut { progress } => (progress, 0.0),
            other => panic!("{other:?} draws nothing"),
        }
    }

    #[test]
    fn a_quarter_or_a_flick_commits_and_less_reverts() {
        for &(name, stance, deltas, open) in LIFTS {
            let (grip, now, _) = dragged(stance, deltas);
            let shown = matches!(grip.lift(now), OverviewStep::Show { .. });
            assert_eq!(shown, open, "{name}");
        }
    }

    #[test]
    fn travel_past_full_is_rubber_banded_and_dips_are_bounded() {
        let (_, _, steps) = dragged(OverviewStance::AtTop(LEFT), &[(0.0, 1000.0)]);
        let (progress, dip) = drawn(steps[0]);
        assert!(progress > 1.0 && progress < 1.2, "{progress}");
        assert!(dip > 25.0 && dip < 26.0, "{dip}");
    }

    #[test]
    fn every_position_follows_the_fingers_from_where_it_was_taken() {
        type Followed = (&'static str, OverviewStance, (f32, f32), f32);
        const CASES: &[Followed] = &[
            ("pull", OverviewStance::AtTop(LEFT), (0.0, 125.0), 0.5),
            ("shut left", OverviewStance::Open(LEFT), (-125.0, 0.0), 0.5),
            ("shut right", OverviewStance::Open(RIGHT), (125.0, 0.0), 0.5),
            ("shut up", OverviewStance::AtEnd(LEFT), (0.0, -125.0), 0.5),
            ("caught, upwards", closing(0.6), (0.0, -25.0), 0.5),
            (
                "inward stops open",
                OverviewStance::Open(LEFT),
                (90.0, 0.0),
                1.0,
            ),
            ("caught, sideways", closing(0.6), (25.0, 0.0), 0.7),
            ("caught, downwards", closing(0.6), (0.0, 25.0), 0.7),
            ("caught past full", opening(1.015), (0.0, 0.0), 1.015),
            ("stops at shut", closing(0.1), (-90.0, 0.0), 0.0),
        ];
        for &(name, stance, delta, wanted) in CASES {
            let (_, _, steps) = dragged(stance, &[delta]);
            let (progress, _) = drawn(steps[0]);
            assert!((progress - wanted).abs() < 1e-5, "{name}: {progress}");
        }
    }

    #[test]
    fn going_back_from_an_end_moves_at_once() {
        let stance = OverviewStance::Open(LEFT);
        let (_, _, steps) = dragged(stance, &[(-25.0, 0.0), (100.0, 0.0), (-25.0, 0.0)]);
        assert_eq!(drawn(steps[2]).0, 0.9);
    }

    #[test]
    fn taking_it_again_keeps_the_drawn_position() {
        let stance = OverviewStance::AtTop(LEFT);
        let (mut grip, now, steps) = dragged(stance, &[(0.0, 500.0)]);
        grip.regrab(now);
        assert!(grip.is_undecided());
        assert_eq!(drawn(grip.step()), drawn(steps[0]));
        let after = grip.drag((-25.0, 0.0), now + FRAME);
        assert!(drawn(after).0 < drawn(steps[0]).0, "{after:?}");
    }
}

use std::cmp::Ordering;

use crate::ide::swipe::facts::guard::Guard;
use crate::ide::swipe::track::stop::ide_stop::IdeStop;
use crate::ide::swipe::track::swipe_travel::SwipeTravel;
use crate::ide::swipe::track::trail::finger_trail::FingerTrail;
use crate::ide::swipe::track::trail::track_point::TrackPoint;
use crate::layout::tree::axis::Axis;
use crate::layout::tree::edge::Edge;

const FLICK_TRAVEL: f32 = 80.0;
const FLICK_SPEED: f32 = 0.9;
const UPPER_FROM: f32 = 0.4;
const UPPER_BACKWARD_FROM: f32 = 0.6;
const HALF: f32 = 0.5;
const ARRIVED: f32 = 0.001;
const MS_PER_SECOND: f32 = 1000.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Settled {
    pub form: IdeStop,
    pub edge: Edge,
    pub velocity: f32,
}

impl Settled {
    #[must_use]
    pub fn lifted(
        travel: &SwipeTravel,
        trail: &FingerTrail,
        guard: Guard,
        at: f64,
    ) -> Self {
        let motion = (trail.travelled(), trail.velocity(at));
        let point = travel.place(motion.0);
        let last = travel.track().stops().len().saturating_sub(1);
        let to = destination(travel, point, guard, motion).min(last);
        Self::resting(travel, to, glide_speed(travel, point, (to, motion.1)))
    }

    #[must_use]
    pub fn back(travel: &SwipeTravel) -> Self {
        Self::resting(travel, travel.track().start(), 0.0)
    }

    fn resting(
        travel: &SwipeTravel,
        index: usize,
        velocity: f32,
    ) -> Self {
        let (form, edge) = travel.track().resting(index);
        Self {
            form,
            edge,
            velocity,
        }
    }
}

fn destination(
    travel: &SwipeTravel,
    point: TrackPoint,
    guard: Guard,
    motion: (f32, f32),
) -> usize {
    let (dist, speed) = motion;
    if guard == Guard::AtEnd {
        return guarded(travel, point, dist);
    }
    if dist.abs() >= FLICK_TRAVEL && speed.abs() > FLICK_SPEED {
        return swapped(travel, flicked(travel, point, (dist, speed)));
    }
    point.segment + usize::from(point.k > upper_from(speed))
}

fn guarded(
    travel: &SwipeTravel,
    point: TrackPoint,
    dist: f32,
) -> usize {
    let ahead = dist > 0.0;
    if ahead != (point.k > HALF) {
        return travel.track().start();
    }
    point.segment + usize::from(ahead)
}

fn upper_from(speed: f32) -> f32 {
    if speed < 0.0 {
        return UPPER_BACKWARD_FROM;
    }
    UPPER_FROM
}

fn flicked(
    travel: &SwipeTravel,
    point: TrackPoint,
    (dist, speed): (f32, f32),
) -> usize {
    let start = travel.track().start();
    let (behind, ahead) = (start.saturating_sub(1), start + 1);
    let forward = speed > 0.0;
    if forward != (dist > 0.0) {
        let passing = point.segment + usize::from(forward);
        return passing.clamp(behind, ahead);
    }
    if forward {
        return ahead;
    }
    behind
}

fn swapped(
    travel: &SwipeTravel,
    to: usize,
) -> usize {
    let track = travel.track();
    let start = track.start();
    let past = match to.cmp(&start) {
        Ordering::Greater => Some(start + 2),
        Ordering::Less => start.checked_sub(2),
        Ordering::Equal => None,
    };
    let upright = |stop| matches!(stop, IdeStop::Dock(edge) if edge.axis() == Axis::Vertical);
    let beyond = past.filter(|past| *past < track.stops().len() && upright(track.stop(*past)));
    let swaps = travel.axis() == Axis::Vertical && upright(track.stop(start));
    match beyond {
        Some(past) if swaps && track.stop(to) == IdeStop::Full => past,
        _ => to,
    }
}

fn glide_speed(
    travel: &SwipeTravel,
    point: TrackPoint,
    (to, speed): (usize, f32),
) -> f32 {
    let banded = !(0.0..=1.0).contains(&point.k);
    let left = place_of(to) - place_of(point.segment) - point.k;
    if banded || left.abs() < ARRIVED {
        return 0.0;
    }
    speed * MS_PER_SECOND / travel.span(point.segment) / left
}

fn place_of(index: usize) -> f32 {
    u16::try_from(index).map_or(0.0, f32::from)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::ide::swipe::facts::guard::Guard;
    use crate::ide::swipe::track::stop::ide_stop::IdeStop::{Closed, Dock, Full};
    use crate::ide::swipe::track::stop::stop_track::StopTrack;
    use crate::ide::swipe::track::swipe_travel::SwipeTravel;
    use crate::ide::swipe::track::trail::drawn_point::DrawnPoint;
    use crate::ide::swipe::track::trail::finger_trail::FingerTrail;
    use crate::layout::tree::geometry::rect::Rect;

    const L: Edge = Edge::Left;
    const R: Edge = Edge::Right;
    const T: Edge = Edge::Top;
    const B: Edge = Edge::Bottom;

    const ROOMY: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 1206.0,
        height: 806.0,
    };

    fn travel(
        from: IdeStop,
        toward: Edge,
    ) -> SwipeTravel {
        let track = StopTrack::along(from, toward, ROOMY);
        SwipeTravel::over(&track, toward.axis(), ROOMY, 0.5)
    }

    #[derive(Debug, Clone, Copy)]
    enum Pace {
        Flicked(f32),
        Rested(f32),
        Reversed(f32, f32),
    }

    fn trail(pace: Pace) -> FingerTrail {
        let mut trail = FingerTrail::default();
        let moves = match pace {
            Pace::Flicked(dist) => {
                let step = 15.0_f32.copysign(dist);
                [(dist - 2.0 * step, 1.0), (step, 1.19), (step, 1.2)]
            },
            Pace::Rested(dist) => [(dist, 0.1), (0.0, 0.2), (0.0, 0.3)],
            Pace::Reversed(out, back) => [(out, 1.0), (-back + 20.0, 1.19), (-20.0, 1.2)],
        };
        for (delta, at) in moves {
            trail.advance(delta, at);
        }
        trail
    }

    fn settle(
        travel: &SwipeTravel,
        guard: Guard,
        pace: Pace,
    ) -> (IdeStop, Edge) {
        let settled = Settled::lifted(travel, &trail(pace), guard, 1.21);
        (settled.form, settled.edge)
    }

    type Case = (IdeStop, Edge, Pace, (IdeStop, Edge));

    fn check(
        guard: Guard,
        cases: &[Case],
    ) {
        for (from, toward, pace, expected) in cases {
            let settled = settle(&travel(*from, *toward), guard, *pace);
            assert_eq!(settled, *expected, "{from:?} toward {toward:?} {pace:?}");
        }
    }

    #[test]
    fn a_flick_moves_exactly_one_stop() {
        let cases = [
            (Closed(L), R, Pace::Flicked(100.0), (Dock(L), L)),
            (Closed(L), R, Pace::Flicked(2500.0), (Dock(L), L)),
            (Dock(L), R, Pace::Flicked(100.0), (Full, L)),
            (Dock(L), R, Pace::Flicked(-100.0), (Closed(L), L)),
            (Full, R, Pace::Flicked(90.0), (Dock(R), R)),
            (Closed(L), R, Pace::Flicked(70.0), (Closed(L), L)),
            (Closed(L), R, Pace::Reversed(400.0, 200.0), (Closed(L), L)),
        ];
        check(Guard::Free, &cases);
    }

    #[test]
    fn a_slow_drag_passes_several_and_settles_at_the_nearest() {
        let cases = [
            (Closed(L), R, Pace::Rested(290.0), (Closed(L), L)),
            (Closed(L), R, Pace::Rested(310.0), (Dock(L), L)),
            (Closed(L), R, Pace::Rested(2130.0), (Dock(R), R)),
            (Closed(L), R, Pace::Rested(1200.0), (Full, L)),
            (Closed(L), R, Pace::Rested(4000.0), (Closed(R), R)),
            (Full, R, Pace::Rested(-500.0), (Dock(L), L)),
        ];
        check(Guard::Free, &cases);
    }

    #[test]
    fn a_flick_swaps_top_and_bottom_in_one() {
        let cases = [
            (Dock(B), T, Pace::Flicked(100.0), (Dock(T), T)),
            (Dock(T), B, Pace::Flicked(100.0), (Dock(B), B)),
            (Dock(L), R, Pace::Flicked(100.0), (Full, L)),
            (Dock(R), T, Pace::Flicked(100.0), (Full, R)),
            (Closed(B), T, Pace::Flicked(100.0), (Dock(B), B)),
        ];
        check(Guard::Free, &cases);
    }

    #[test]
    fn a_guarded_swipe_never_flicks() {
        let cases = [
            (Closed(L), R, Pace::Flicked(100.0), (Closed(L), L)),
            (Closed(L), R, Pace::Flicked(400.0), (Dock(L), L)),
            (Dock(L), R, Pace::Flicked(-100.0), (Dock(L), L)),
            (Dock(L), R, Pace::Flicked(-500.0), (Closed(L), L)),
        ];
        check(Guard::AtEnd, &cases);
    }

    #[test]
    fn a_second_flick_that_catches_the_first_goes_one_stop_further() {
        let gliding = DrawnPoint {
            from: Closed(L),
            to: Dock(L),
            k: 0.6,
        };
        let cases = [(100.0, (Full, L)), (-100.0, (Closed(L), L))];
        for (dist, expected) in cases {
            let caught = travel(Dock(L), R).caught(gliding, 0.0).expect("on it");
            let settled = settle(&caught, Guard::Free, Pace::Flicked(dist));
            assert_eq!(settled, expected, "{dist}");
        }
    }

    #[test]
    fn the_release_carries_the_fingers_velocity_into_the_glide() {
        let rate = 1500.0 / 750.0;
        let cases = [
            (
                "on",
                Guard::Free,
                Pace::Flicked(100.0),
                rate / (1.0 - 100.0 / 750.0),
            ),
            (
                "far",
                Guard::Free,
                Pace::Flicked(2500.0),
                -1500.0 / 747.5 / (1.0 + 742.5 / 747.5),
            ),
            (
                "kept back",
                Guard::AtEnd,
                Pace::Flicked(150.0),
                -rate / (150.0 / 750.0),
            ),
            ("at rest", Guard::Free, Pace::Rested(310.0), 0.0),
            ("past the end", Guard::Free, Pace::Flicked(-100.0), 0.0),
        ];
        let from_closed = travel(Closed(L), R);
        for (name, guard, pace, expected) in cases {
            let velocity = Settled::lifted(&from_closed, &trail(pace), guard, 1.21).velocity;
            assert!((velocity - expected).abs() < 1e-3, "{name}: {velocity}");
        }
    }

    #[test]
    fn an_aborted_swipe_goes_back_where_it_started_at_rest() {
        let cases = [(Dock(L), R, L), (Full, R, L), (Closed(B), T, B)];
        for (from, toward, edge) in cases {
            let back = Settled::back(&travel(from, toward));
            let expected = (from, edge, 0.0);
            assert_eq!((back.form, back.edge, back.velocity), expected, "{from:?}");
        }
    }
}

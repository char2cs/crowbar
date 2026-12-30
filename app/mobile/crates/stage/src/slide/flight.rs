use std::time::Instant;

use crate::slide::arrival::Arrival;
use crate::slide::motion::Motion;
use crate::slide::spring::Spring;

const REST_DISTANCE: f32 = 0.001;
const REST_SPEED: f32 = 0.02;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Flight {
    pub(crate) spring: Spring,
    pub(crate) since: Instant,
    pub(crate) from: (f32, f32),
    pub(crate) target: f32,
    pub(crate) arrival: Arrival,
}

impl Flight {
    pub(crate) fn under(
        self,
        motion: Motion,
    ) -> Option<Self> {
        (motion == Motion::Full).then_some(self)
    }

    pub(crate) fn at(
        &self,
        now: Instant,
    ) -> Option<(f32, f32)> {
        let start = self.from.0 - self.target;
        let elapsed = now.saturating_duration_since(self.since);
        let (distance, speed) = self.spring.after(elapsed, (start, self.from.1));
        let is_at_rest = distance.abs() < REST_DISTANCE && speed.abs() < REST_SPEED;
        let has_arrived = self.arrival == Arrival::Stops && distance * start <= 0.0;
        if is_at_rest || has_arrived {
            return None;
        }
        Some((self.target + distance, speed))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    fn landing(
        arrival: Arrival,
        from: (f32, f32),
        since: Instant,
    ) -> Flight {
        Flight {
            spring: Spring::Page,
            since,
            from,
            target: 1.0,
            arrival,
        }
    }

    #[test]
    fn with_reduced_motion_nothing_flies() {
        let flight = landing(Arrival::Turns, (0.0, 3.0), Instant::now());
        let cases = [(Motion::Full, Some(flight)), (Motion::Reduced, None)];
        for (motion, flies) in cases {
            assert_eq!(flight.under(motion), flies, "{motion:?}");
        }
    }

    #[test]
    fn a_flight_that_stops_never_passes_its_target_and_one_that_turns_does() {
        type Case = (Arrival, (f32, f32), bool);
        const CASES: [Case; 5] = [
            (Arrival::Stops, (0.9, 9.0), false),
            (Arrival::Stops, (1.0, 9.0), false),
            (Arrival::Turns, (0.9, 9.0), true),
            (Arrival::Turns, (1.0, 9.0), true),
            (Arrival::Turns, (0.9, 0.0), false),
        ];
        let since = Instant::now();
        for (arrival, from, passes) in CASES {
            let flight = landing(arrival, from, since);
            let mut seen =
                (1..400).filter_map(|step| flight.at(since + Duration::from_millis(step)));
            let has_passed = seen.any(|(position, _)| position > 1.0);
            assert_eq!(has_passed, passes, "{arrival:?} from {from:?}");
            assert_eq!(flight.at(since + Duration::from_secs(2)), None);
        }
    }
}

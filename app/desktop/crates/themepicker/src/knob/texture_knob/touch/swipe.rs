use std::time::{Duration, Instant};

use gradient::Turn;

const GAP: Duration = Duration::from_millis(200);
const REST: Duration = Duration::from_millis(350);
const THRESHOLD: f64 = 40.0;

#[derive(Debug, Default)]
pub(in super::super) struct Swipe {
    sum: f64,
    last_event: Option<Instant>,
    last_turn: Option<Instant>,
}

impl Swipe {
    pub(in super::super) fn turn(
        &mut self,
        dx: f64,
        at: Instant,
    ) -> Option<Turn> {
        let last = self.last_event.replace(at);
        if last.is_some_and(|last| at.duration_since(last) > GAP) {
            self.sum = 0.0;
        }
        self.sum += dx;
        let resting = self
            .last_turn
            .is_some_and(|last| at.duration_since(last) < REST);
        if self.sum.abs() < THRESHOLD || resting {
            return None;
        }
        let forward = (self.sum > 0.0).then_some(Turn::Next);
        self.sum = 0.0;
        self.last_turn = Some(at);
        Some(forward.unwrap_or(Turn::Previous))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (u64, f64, Option<Turn>);

    const CASES: &[Case] = &[
        (0, 25.0, None),
        (50, 20.0, Some(Turn::Next)),
        (100, 50.0, None),
        (200, 5.0, None),
        (390, 1.0, None),
        (410, 1.0, Some(Turn::Next)),
        (900, -45.0, Some(Turn::Previous)),
    ];

    #[test]
    fn a_swipe_turns_past_forty_and_at_most_every_350_ms() {
        let mut swipe = Swipe::default();
        let start = Instant::now();
        for &(millis, dx, turn) in CASES {
            let at = start + Duration::from_millis(millis);
            assert_eq!(swipe.turn(dx, at), turn, "at {millis}");
        }
    }
}

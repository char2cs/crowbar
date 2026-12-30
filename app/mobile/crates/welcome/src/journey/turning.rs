use std::time::Instant;

use stage::{Track, Ways};

use crate::journey::clock::Clock;
use crate::journey::{Journey, SHUT, stop_of};

impl Journey {
    pub(crate) fn hold(
        &mut self,
        width: f32,
        now: Instant,
    ) {
        let here = stop_of(self.at);
        let limits = ((here - 1.0).max(SHUT), here);
        self.page
            .hold(Track::between(limits, Ways::alike(width)), now);
    }

    pub(crate) fn follow(
        &mut self,
        travelled: f32,
    ) {
        self.page.follow(-travelled);
    }

    pub(crate) fn release(
        &mut self,
        speed: f32,
        (now, motion): Clock,
    ) {
        self.page.release(-speed, now, motion);
        let turned_back = self.page.target() < stop_of(self.at);
        self.at -= usize::from(turned_back);
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use stage::Motion;

    use super::*;
    use crate::journey::step::Step;

    const LATER: Duration = Duration::from_secs(5);
    const PHONE: f32 = 402.0;

    fn at_address() -> (Journey, Instant) {
        let mut journey = Journey::begin(Step::Scan, 1.0);
        let now = Instant::now();
        journey.go_to(Step::Address, (now, Motion::Full));
        (journey, now + LATER)
    }

    #[test]
    fn a_finger_turns_one_page_back_or_lets_it_fall_back() {
        const CASES: [(f32, f32, Step); 4] = [
            (260.0, 0.0, Step::Scan),
            (60.0, 1200.0, Step::Scan),
            (60.0, 0.0, Step::Address),
            (-200.0, -900.0, Step::Address),
        ];
        for (travelled, speed, wanted) in CASES {
            let (mut journey, now) = at_address();
            journey.hold(PHONE, now);
            journey.follow(travelled);
            journey.release(speed, (now, Motion::Full));
            assert_eq!(journey.step(), wanted, "{travelled} at {speed}");
        }
    }
}

use std::time::Instant;

use crate::journey::{Journey, OPEN};

impl Journey {
    pub(crate) fn settle(
        &mut self,
        now: Instant,
    ) {
        if !self.page.is_moving(now) {
            self.path.truncate(self.at + 1);
        }
    }

    pub(crate) fn has_arrived(
        &self,
        now: Instant,
    ) -> bool {
        !self.page.is_moving(now) && !self.open.is_moving(now) && self.open.target() >= OPEN
    }

    pub(crate) fn is_moving(
        &self,
        now: Instant,
    ) -> bool {
        let slides = [self.page, self.lock, self.open, self.land];
        slides.iter().any(|slide| slide.is_moving(now))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use stage::Motion;

    use super::*;
    use crate::journey::step::Step;

    #[test]
    fn a_page_has_arrived_when_it_stands_still_and_at_once_with_less_motion() {
        const CASES: [(Motion, u64, bool); 4] = [
            (Motion::Full, 0, false),
            (Motion::Full, 60, false),
            (Motion::Full, 5000, true),
            (Motion::Reduced, 0, true),
        ];
        for (motion, later, wanted) in CASES {
            let mut journey = Journey::begin(Step::Welcome, OPEN);
            let now = Instant::now();
            journey.go_to(Step::Scan, (now, motion));
            let then = now + Duration::from_millis(later);
            assert_eq!(journey.has_arrived(then), wanted, "{motion:?} {later}");
            assert_eq!(journey.is_moving(then), !wanted, "{motion:?} {later}");
        }
    }
}

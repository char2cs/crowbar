use crate::ide::swipe::facts::scroll_facts::ScrollFacts;
use crate::ide::swipe::facts::swipe_part::SwipePart;
use crate::ide::swipe::gesture::gate::claim::Claim;
use crate::ide::swipe::gesture::gate::ruling::Ruling;
use crate::ide::swipe::gesture::step::gesture_input::GestureInput;
use crate::ide::swipe::gesture::step::gesture_stage::GestureStage;
use crate::ide::swipe::gesture::step::gesture_step::GestureStep;
use crate::ide::swipe::gesture::step::pending_touch::{PendingTouch, along};

#[derive(Debug, Clone, Default)]
pub struct IdeGesture {
    serial: u64,
    stage: GestureStage,
    waiting: Option<PendingTouch>,
}

impl IdeGesture {
    pub fn feed(
        &mut self,
        input: GestureInput,
    ) -> GestureStep {
        match input {
            GestureInput::Touch { part, point } => self.touch(part, point),
            GestureInput::Move { finger, scroll, at } => self.moved(finger, scroll, at),
            GestureInput::Probed { serial, facts } => self.probed(serial, facts),
            GestureInput::Lift { at } => self.lift(at),
            GestureInput::Cancel => self.cancel(),
        }
    }

    fn touch(
        &mut self,
        part: SwipePart,
        point: (f32, f32),
    ) -> GestureStep {
        match std::mem::take(&mut self.stage) {
            GestureStage::Pending(touch) if touch.is_untouched() => {
                self.stage = GestureStage::Pending(touch);
                return GestureStep::Idle;
            },
            GestureStage::Pending(touch) if touch.lifted.is_some() => self.waiting = Some(touch),
            _ => {},
        }
        self.serial += 1;
        let serial = self.serial;
        self.stage = GestureStage::Pending(PendingTouch::opened(serial, part));
        GestureStep::Probe { serial, point }
    }

    fn moved(
        &mut self,
        finger: (f32, f32),
        scroll: (f32, f32),
        at: f64,
    ) -> GestureStep {
        if let GestureStage::Swiping(toward) = self.stage {
            let delta = along(toward, finger);
            return GestureStep::Advance { delta, at };
        }
        let GestureStage::Pending(touch) = &mut self.stage else {
            return GestureStep::Idle;
        };
        if touch.lifted.is_some() {
            return GestureStep::Idle;
        }
        touch.track(finger, scroll, at);
        self.rule()
    }

    fn probed(
        &mut self,
        serial: u64,
        facts: ScrollFacts,
    ) -> GestureStep {
        if let Some(touch) = self.waiting.take_if(|touch| touch.serial == serial) {
            return answer_late(touch, facts);
        }
        let GestureStage::Pending(touch) = &mut self.stage else {
            return GestureStep::Idle;
        };
        if touch.serial != serial {
            return GestureStep::Idle;
        }
        touch.facts = Some(facts);
        self.rule()
    }

    fn rule(&mut self) -> GestureStep {
        let GestureStage::Pending(touch) = &self.stage else {
            return GestureStep::Idle;
        };
        match touch.ruling() {
            Ruling::Waiting => GestureStep::Idle,
            Ruling::Passed => {
                self.stage = GestureStage::Idle;
                GestureStep::Idle
            },
            Ruling::Claimed(claim) => self.claimed(claim),
        }
    }

    fn claimed(
        &mut self,
        claim: Claim,
    ) -> GestureStep {
        self.waiting = None;
        self.stage = match claim.lifted {
            Some(_) => GestureStage::Idle,
            None => GestureStage::Swiping(claim.toward),
        };
        GestureStep::Claim(claim)
    }

    fn lift(
        &mut self,
        at: f64,
    ) -> GestureStep {
        match std::mem::take(&mut self.stage) {
            GestureStage::Swiping(_) => return GestureStep::Release { at },
            GestureStage::Pending(mut touch) if touch.heading().is_some() => {
                touch.lifted = Some(at);
                self.stage = GestureStage::Pending(touch);
            },
            _ => {},
        }
        GestureStep::Idle
    }

    fn cancel(&mut self) -> GestureStep {
        match &self.stage {
            GestureStage::Pending(touch) if touch.lifted.is_some() => GestureStep::Idle,
            GestureStage::Swiping(_) => {
                self.stage = GestureStage::Idle;
                GestureStep::Abort
            },
            GestureStage::Pending(_) | GestureStage::Idle => {
                self.stage = GestureStage::Idle;
                GestureStep::Idle
            },
        }
    }
}

fn answer_late(
    mut touch: PendingTouch,
    facts: ScrollFacts,
) -> GestureStep {
    touch.facts = Some(facts);
    match touch.ruling() {
        Ruling::Claimed(claim) => GestureStep::Claim(claim),
        Ruling::Waiting | Ruling::Passed => GestureStep::Idle,
    }
}

#[cfg(test)]
mod tests {
    use super::GestureInput::{Cancel, Lift, Move, Probed, Touch};
    use super::GestureStep::{Abort, Advance, Idle, Probe, Release};
    use super::*;
    use crate::ide::swipe::facts::guard::Guard;
    use crate::ide::swipe::facts::reach::Reach;
    use crate::ide::swipe::track::trail::finger_trail::FingerTrail;
    use crate::layout::tree::axis::Axis;
    use crate::layout::tree::edge::Edge;

    const HEADER: ScrollFacts = ScrollFacts {
        handle: true,
        x: Reach::Fixed,
        y: Reach::Fixed,
    };
    const MESSAGES: ScrollFacts = ScrollFacts {
        handle: false,
        x: Reach::Fixed,
        y: Reach::Fixed,
    };
    const POINT: (f32, f32) = (3.0, 4.0);

    const TOUCH: GestureInput = Touch {
        part: SwipePart::Chat,
        point: POINT,
    };

    fn up(
        by: f32,
        at: f64,
    ) -> GestureInput {
        Move {
            finger: (0.0, -by),
            scroll: (0.0, -by),
            at,
        }
    }

    fn facts(
        serial: u64,
        facts: ScrollFacts,
    ) -> GestureInput {
        Probed { serial, facts }
    }

    fn probe(serial: u64) -> GestureStep {
        Probe {
            serial,
            point: POINT,
        }
    }

    fn claim(
        moves: &[(f32, f64)],
        lifted: Option<f64>,
    ) -> GestureStep {
        let mut travel = FingerTrail::default();
        for (delta, at) in moves {
            travel.advance(*delta, *at);
        }
        GestureStep::Claim(Claim {
            axis: Axis::Vertical,
            toward: Edge::Top,
            guard: Guard::Free,
            travel,
            lifted,
        })
    }

    type Turn = (GestureInput, GestureStep);

    fn walk(steps: &[Turn]) {
        let mut gesture = IdeGesture::default();
        for (at, (input, expected)) in steps.iter().enumerate() {
            assert_eq!(gesture.feed(*input), *expected, "step {at}: {input:?}");
        }
    }

    #[test]
    fn nothing_is_claimed_before_the_facts_arrive_and_a_lift_waits_for_them() {
        walk(&[
            (TOUCH, probe(1)),
            (TOUCH, Idle),
            (up(10.0, 1.0), Idle),
            (up(10.0, 1.01), Idle),
            (up(10.0, 1.02), Idle),
            (
                facts(1, HEADER),
                claim(&[(10.0, 1.0), (10.0, 1.01), (10.0, 1.02)], None),
            ),
            (
                up(5.0, 1.03),
                Advance {
                    delta: 5.0,
                    at: 1.03,
                },
            ),
            (Lift { at: 1.04 }, Release { at: 1.04 }),
        ]);
        walk(&[
            (TOUCH, probe(1)),
            (up(40.0, 1.0), Idle),
            (Lift { at: 1.01 }, Idle),
            (facts(1, HEADER), claim(&[(40.0, 1.0)], Some(1.01))),
            (up(5.0, 1.03), Idle),
        ]);
    }

    #[test]
    fn facts_that_arrive_first_wait_for_the_travel_that_claims() {
        walk(&[
            (TOUCH, probe(1)),
            (facts(1, HEADER), Idle),
            (up(10.0, 1.0), Idle),
            (up(6.0, 1.01), claim(&[(10.0, 1.0), (6.0, 1.01)], None)),
            (Cancel, Abort),
            (up(6.0, 1.02), Idle),
        ]);
        walk(&[
            (TOUCH, probe(1)),
            (up(30.0, 1.0), Idle),
            (facts(1, MESSAGES), Idle),
            (up(30.0, 1.01), Idle),
            (facts(1, HEADER), Idle),
            (Lift { at: 1.02 }, Idle),
        ]);
    }

    #[test]
    fn a_stale_serial_is_ignored() {
        let superseded: &[Turn] = &[
            (TOUCH, probe(1)),
            (up(30.0, 1.0), Idle),
            (Cancel, Idle),
            (TOUCH, probe(2)),
            (up(30.0, 2.0), Idle),
            (facts(1, HEADER), Idle),
            (facts(2, HEADER), claim(&[(30.0, 2.0)], None)),
        ];
        let lifted_short: &[Turn] = &[
            (TOUCH, probe(1)),
            (up(2.0, 1.0), Idle),
            (Lift { at: 1.01 }, Idle),
            (facts(1, HEADER), Idle),
        ];
        let cases = [superseded, lifted_short];
        for steps in cases {
            walk(steps);
        }
    }

    #[test]
    fn momentum_after_a_claim_advances_nothing() {
        walk(&[
            (TOUCH, probe(1)),
            (facts(1, HEADER), Idle),
            (up(30.0, 1.0), claim(&[(30.0, 1.0)], None)),
            (Lift { at: 1.01 }, Release { at: 1.01 }),
            (up(30.0, 1.02), Idle),
            (Lift { at: 1.03 }, Idle),
            (Cancel, Idle),
        ]);
    }

    #[test]
    fn a_swipe_lifted_before_its_reply_survives_the_next_touch() {
        walk(&[
            (TOUCH, probe(1)),
            (up(30.0, 1.0), Idle),
            (Lift { at: 1.01 }, Idle),
            (TOUCH, probe(2)),
            (Cancel, Idle),
            (TOUCH, probe(3)),
            (up(30.0, 1.1), Idle),
            (facts(1, HEADER), claim(&[(30.0, 1.0)], Some(1.01))),
            (facts(3, HEADER), claim(&[(30.0, 1.1)], None)),
        ]);
        walk(&[
            (TOUCH, probe(1)),
            (up(30.0, 1.0), Idle),
            (Lift { at: 1.01 }, Idle),
            (TOUCH, probe(2)),
            (facts(2, HEADER), Idle),
            (up(30.0, 1.1), claim(&[(30.0, 1.1)], None)),
            (facts(1, HEADER), Idle),
        ]);
    }

    #[test]
    fn back_to_back_swipes_are_each_claimed() {
        let mut steps = Vec::new();
        for serial in 1..4_u64 {
            steps.extend([
                (TOUCH, probe(serial)),
                (facts(serial, HEADER), Idle),
                (up(30.0, 1.0), claim(&[(30.0, 1.0)], None)),
                (Lift { at: 1.01 }, Release { at: 1.01 }),
            ]);
        }
        walk(&steps);
    }
}

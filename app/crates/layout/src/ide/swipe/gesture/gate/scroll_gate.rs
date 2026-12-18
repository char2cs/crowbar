use crate::ide::swipe::gesture::gate::gate_verdict::GateVerdict;
use crate::ide::swipe::gesture::step::gesture_phase::GesturePhase;

#[derive(Debug, Clone, Default)]
pub struct ScrollGate {
    claimed: bool,
}

impl ScrollGate {
    pub fn claim(&mut self) {
        self.claimed = true;
    }

    pub fn verdict(
        &mut self,
        phase: GesturePhase,
    ) -> GateVerdict {
        match phase {
            GesturePhase::MayBegin | GesturePhase::Began => {
                self.claimed = false;
                GateVerdict::Pass
            },
            GesturePhase::Changed | GesturePhase::Momentum if self.claimed => GateVerdict::Swallow,
            _ => GateVerdict::Pass,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::GateVerdict::{Pass, Swallow};
    use super::GesturePhase::{Began, Cancelled, Changed, Ended, MayBegin, Momentum};
    use super::*;

    fn assert_gives(
        gate: &mut ScrollGate,
        cases: &[(GesturePhase, GateVerdict)],
    ) {
        for (phase, verdict) in cases {
            assert_eq!(gate.verdict(*phase), *verdict, "{phase:?}");
        }
    }

    #[test]
    fn the_gate_swallows_only_between_claim_and_lift() {
        let before = [
            (MayBegin, Pass),
            (Began, Pass),
            (Changed, Pass),
            (Momentum, Pass),
        ];
        let claimed = [
            (Changed, Swallow),
            (Ended, Pass),
            (Momentum, Swallow),
            (Cancelled, Pass),
            (Momentum, Swallow),
        ];
        for restart in [MayBegin, Began] {
            let mut gate = ScrollGate::default();
            assert_gives(&mut gate, &before);
            gate.claim();
            assert_gives(&mut gate, &claimed);
            assert_gives(&mut gate, &[(restart, Pass), (Changed, Pass)]);
        }
    }
}

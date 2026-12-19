use std::cell::{Cell, RefCell};

use async_channel::{Receiver, Sender};
use layout::{GateVerdict, GesturePhase, ScrollGate};
use platform::{ScrollPhase, ScrollSample, ScrollVerdict};

use crate::shell::shell_view::drive::hosts::swipe::input::swipe_input::SwipeInput;

pub(crate) struct SwipeWire {
    window_view: Cell<Option<usize>>,
    gate: RefCell<ScrollGate>,
    gesture: Cell<u64>,
    rested: Cell<bool>,
    inputs: Sender<SwipeInput>,
}

impl SwipeWire {
    pub(crate) fn open() -> (Self, Receiver<SwipeInput>) {
        let (inputs, heard) = async_channel::unbounded();
        let wire = Self {
            window_view: Cell::default(),
            gate: RefCell::default(),
            gesture: Cell::default(),
            rested: Cell::default(),
            inputs,
        };
        (wire, heard)
    }

    pub(crate) fn aim_at(
        &self,
        window_view: Option<usize>,
    ) {
        self.window_view.set(window_view);
    }

    pub(crate) fn hear(
        &self,
        sample: ScrollSample,
    ) -> ScrollVerdict {
        let ours = sample
            .window_view
            .filter(|_| sample.window_view == self.window_view.get());
        if ours.is_none() {
            return ScrollVerdict::Pass;
        }
        self.count(sample.phase);
        let verdict = self.gate.borrow_mut().verdict(gated(sample.phase));
        let gesture = self.gesture.get();
        let heard = self.inputs.try_send(SwipeInput::Scroll { sample, gesture });
        match verdict {
            GateVerdict::Swallow if heard.is_ok() => ScrollVerdict::Swallow,
            GateVerdict::Swallow | GateVerdict::Pass => ScrollVerdict::Pass,
        }
    }

    pub(crate) fn claim(
        &self,
        gesture: u64,
    ) {
        if gesture == self.gesture.get() {
            self.gate.borrow_mut().claim();
        }
    }

    pub(crate) fn inputs(&self) -> Sender<SwipeInput> {
        self.inputs.clone()
    }

    fn count(
        &self,
        phase: ScrollPhase,
    ) {
        let rested = self.rested.replace(phase == ScrollPhase::MayBegin);
        let began = phase == ScrollPhase::Began && !rested;
        if began || phase == ScrollPhase::MayBegin {
            self.gesture.set(self.gesture.get() + 1);
        }
    }
}

const fn gated(phase: ScrollPhase) -> GesturePhase {
    match phase {
        ScrollPhase::MayBegin => GesturePhase::MayBegin,
        ScrollPhase::Began => GesturePhase::Began,
        ScrollPhase::Changed => GesturePhase::Changed,
        ScrollPhase::Ended => GesturePhase::Ended,
        ScrollPhase::Cancelled => GesturePhase::Cancelled,
        ScrollPhase::Momentum => GesturePhase::Momentum,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::shell_view::drive::hosts::swipe::test_support::{VIEW, sample};

    fn heard(
        wire: &SwipeWire,
        phase: ScrollPhase,
    ) -> ScrollVerdict {
        wire.hear(sample(phase, (0.0, 0.0), (0.0, 0.0)))
    }

    fn numbered(inputs: &Receiver<SwipeInput>) -> Vec<u64> {
        std::iter::from_fn(|| inputs.try_recv().ok())
            .filter_map(|input| match input {
                SwipeInput::Scroll { gesture, .. } => Some(gesture),
                SwipeInput::Probed { .. } => None,
            })
            .collect()
    }

    fn hear_passing(
        wire: &SwipeWire,
        phases: &[ScrollPhase],
    ) {
        for phase in phases {
            assert_eq!(heard(wire, *phase), ScrollVerdict::Pass, "{phase:?}");
        }
    }

    type Counted = (&'static [ScrollPhase], &'static [u64]);

    const CASES: [Counted; 3] = [
        (
            &[
                ScrollPhase::MayBegin,
                ScrollPhase::Began,
                ScrollPhase::Ended,
            ],
            &[1, 1, 1],
        ),
        (
            &[ScrollPhase::Began, ScrollPhase::Changed, ScrollPhase::Began],
            &[1, 1, 2],
        ),
        (
            &[
                ScrollPhase::MayBegin,
                ScrollPhase::Cancelled,
                ScrollPhase::Began,
            ],
            &[1, 1, 2],
        ),
    ];

    #[test]
    fn a_gesture_is_counted_once_whether_or_not_the_fingers_rested_first() {
        for (phases, numbers) in CASES {
            let (wire, inputs) = SwipeWire::open();
            wire.aim_at(Some(VIEW));
            hear_passing(&wire, phases);
            assert_eq!(numbered(&inputs), numbers, "{phases:?}");
        }
    }

    #[test]
    fn only_the_gesture_still_under_way_can_be_claimed() {
        let (wire, _inputs) = SwipeWire::open();
        wire.aim_at(Some(VIEW));
        heard(&wire, ScrollPhase::Began);
        heard(&wire, ScrollPhase::Began);
        wire.claim(1);
        assert_eq!(heard(&wire, ScrollPhase::Changed), ScrollVerdict::Pass);
        wire.claim(2);
        assert_eq!(heard(&wire, ScrollPhase::Changed), ScrollVerdict::Swallow);
        assert_eq!(heard(&wire, ScrollPhase::Ended), ScrollVerdict::Pass);
        assert_eq!(heard(&wire, ScrollPhase::Momentum), ScrollVerdict::Swallow);
        assert_eq!(heard(&wire, ScrollPhase::Began), ScrollVerdict::Pass);
    }

    #[test]
    fn another_window_s_scrolls_pass_unheard() {
        let (wire, inputs) = SwipeWire::open();
        let ours = sample(ScrollPhase::Began, (0.0, 0.0), (0.0, 0.0));
        let nowhere = ScrollSample {
            window_view: None,
            ..ours
        };
        assert_eq!(wire.hear(ours), ScrollVerdict::Pass);
        assert_eq!(wire.hear(nowhere), ScrollVerdict::Pass);
        wire.aim_at(Some(VIEW + 1));
        assert_eq!(wire.hear(ours), ScrollVerdict::Pass);
        assert_eq!(numbered(&inputs), Vec::<u64>::new());
    }

    #[test]
    fn nothing_is_swallowed_once_nobody_listens() {
        let (wire, inputs) = SwipeWire::open();
        wire.aim_at(Some(VIEW));
        heard(&wire, ScrollPhase::Began);
        wire.claim(1);
        drop(inputs);
        assert_eq!(heard(&wire, ScrollPhase::Changed), ScrollVerdict::Pass);
    }
}

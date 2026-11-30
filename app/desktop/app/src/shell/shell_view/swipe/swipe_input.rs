use layout::ScrollFacts;
use platform::ScrollSample;

#[derive(Debug, Clone, Copy)]
pub(crate) enum SwipeInput {
    Scroll { sample: ScrollSample, gesture: u64 },
    Probed { serial: u64, facts: ScrollFacts },
}

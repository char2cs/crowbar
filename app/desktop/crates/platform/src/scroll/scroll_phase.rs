#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ScrollPhase {
    MayBegin,
    Began,
    Changed,
    Ended,
    Cancelled,
    Momentum,
}

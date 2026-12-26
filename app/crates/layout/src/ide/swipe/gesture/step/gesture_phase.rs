#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum GesturePhase {
    MayBegin,
    Began,
    Changed,
    Ended,
    Cancelled,
    Momentum,
}

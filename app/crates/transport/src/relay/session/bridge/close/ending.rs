#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Ending {
    Closed,
    Gone,
    Refused,
    Idle,
    TooLarge,
    Protocol,
    Stalled,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Reception {
    Applied,
    Stale,
    Held,
    ReadAgain,
}

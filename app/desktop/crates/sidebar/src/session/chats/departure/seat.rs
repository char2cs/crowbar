#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(super) enum Seat {
    Kept(usize),
    Closing(usize),
}

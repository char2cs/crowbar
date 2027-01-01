#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Slot {
    Line(usize),
    Gap,
    Coming(usize),
}

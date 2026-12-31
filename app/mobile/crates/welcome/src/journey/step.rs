#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Step {
    Welcome,
    Scan,
    Address,
    Print,
    Code,
    Spaces,
}

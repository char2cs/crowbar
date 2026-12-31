#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Step {
    Welcome,
    Scan,
    Address,
    Print,
    Code,
    Spaces,
}

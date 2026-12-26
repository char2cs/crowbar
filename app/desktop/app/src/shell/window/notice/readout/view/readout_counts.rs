#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct ReadoutCounts {
    pub(crate) terminals: usize,
    pub(crate) agents: usize,
    pub(crate) spaces: usize,
}

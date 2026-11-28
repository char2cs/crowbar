#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[non_exhaustive]
pub enum Event {
    ChooseFolder,
    CreateSpace,
    MoveWindow,
    /// First run has faded out and can be dropped.
    Left,
}

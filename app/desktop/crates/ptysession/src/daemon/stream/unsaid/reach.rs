#[derive(Debug, Default, Clone, Copy, PartialEq, Eq)]
pub(super) enum Reach {
    #[default]
    Trying,
    Heard,
    Away,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Compare {
    Due,
    Asked,
    Failed,
    Again,
}

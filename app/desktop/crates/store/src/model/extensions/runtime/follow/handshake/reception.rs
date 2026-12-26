#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Reception {
    Held,
    Refetch(String),
}

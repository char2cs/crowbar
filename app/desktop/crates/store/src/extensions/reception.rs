#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Reception {
    Stale,
    Held,
    Refetch(String),
}

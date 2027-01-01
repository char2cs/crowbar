#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Report {
    Bound(String),
    Reattaching,
    Gone,
    Failed(String),
    StopFailed(String),
}

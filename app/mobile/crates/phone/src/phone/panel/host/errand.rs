#[derive(Debug, Clone, PartialEq, Eq)]
pub(super) enum Errand {
    Rename,
    Run(String),
}

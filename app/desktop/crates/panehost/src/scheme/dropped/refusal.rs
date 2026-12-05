#[derive(Debug, thiserror::Error)]
pub(crate) enum Refusal {
    #[error("not a file dropped here")]
    NotGranted,
    #[error("not a file")]
    NotAFile,
    #[error("unreadable: {0}")]
    Unreadable(#[from] std::io::Error),
    #[error("over the limit")]
    TooLarge,
}

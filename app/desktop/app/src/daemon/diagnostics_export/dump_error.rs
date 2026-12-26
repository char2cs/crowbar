#[derive(Debug, thiserror::Error)]
pub(super) enum DumpError {
    #[error(transparent)]
    Fetch(#[from] supervisor::Error),
    #[error("timed out: {0}")]
    TimedOut(#[from] tokio::time::error::Elapsed),
    #[error("the answer is not JSON: {0}")]
    Decode(#[from] serde_json::Error),
    #[error("the answer has no {0}")]
    Lacks(&'static str),
}

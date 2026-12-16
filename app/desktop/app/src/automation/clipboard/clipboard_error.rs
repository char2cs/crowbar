#[derive(Debug, thiserror::Error)]
pub(crate) enum ClipboardError {
    #[error("clipboard.set needs exactly one of text or image")]
    NotOneSource,
    #[error("{0:?} is not a png, jpeg, webp or gif image path")]
    UnknownImage(String),
    #[error("the image {path:?} could not be read: {source}")]
    Unreadable {
        path: String,
        source: std::io::Error,
    },
}

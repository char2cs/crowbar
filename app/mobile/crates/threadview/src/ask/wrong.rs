#[derive(Debug, Clone, Copy, PartialEq, Eq, thiserror::Error)]
pub(crate) enum Wrong {
    #[error("Type a name first.")]
    NoName,
    #[error("Type one emoji, or choose a picture.")]
    NotAnEmoji,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Command {
    Heard,
    Retry,
    Resend,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum StreamControl {
    Resubscribe,
    FollowScopes,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub(crate) enum ChildOrder {
    #[default]
    Listed,
    ChatsFirst,
}

use protocol::PaneId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Shown {
    Tab(PaneId),
    NewTab,
}

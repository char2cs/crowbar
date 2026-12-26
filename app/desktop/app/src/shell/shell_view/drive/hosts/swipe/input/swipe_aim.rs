use protocol::PaneId;

#[derive(Debug, Clone)]
pub(crate) struct SwipeAim {
    pub(crate) group: PaneId,
    pub(crate) gesture: u64,
}

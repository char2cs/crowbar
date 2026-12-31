use protocol::PaneId;

#[derive(Debug)]
pub(super) struct Held {
    pub(super) pane: PaneId,
    pub(super) first: Vec<PaneId>,
}

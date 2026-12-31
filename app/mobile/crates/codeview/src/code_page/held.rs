use protocol::PaneId;
use sheet::Frame;

#[derive(Debug)]
pub(super) struct Held {
    pub(super) pane: PaneId,
    pub(super) first: Vec<PaneId>,
    pub(super) from: Option<Frame>,
}

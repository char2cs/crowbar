use protocol::{PaneId, RequestId, Wish};

#[derive(Debug, Clone)]
pub(crate) struct Wished {
    pub(super) pane: PaneId,
    pub(super) id: RequestId,
    pub(super) wish: Wish,
    pub(super) picked: Vec<String>,
    pub(super) is_said: bool,
}

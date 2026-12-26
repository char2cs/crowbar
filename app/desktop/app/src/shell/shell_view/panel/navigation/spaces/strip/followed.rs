use protocol::PaneId;

#[derive(Default, PartialEq, Eq)]
pub(crate) struct Followed {
    pub(super) pane: Option<PaneId>,
    pub(super) visit: Option<String>,
    pub(super) chosen: String,
}

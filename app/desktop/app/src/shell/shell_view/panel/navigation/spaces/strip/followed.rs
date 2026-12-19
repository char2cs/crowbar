use protocol::PaneId;

#[derive(Default, PartialEq, Eq)]
pub(crate) struct Followed {
    pub(crate) pane: Option<PaneId>,
    pub(super) visit: Option<String>,
    pub(crate) chosen: String,
}

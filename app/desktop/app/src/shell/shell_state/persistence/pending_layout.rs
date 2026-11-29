use crate::shell::shell_state::persistence::layout_snapshot::LayoutSnapshot;

#[derive(Debug, Default)]
pub(crate) struct PendingLayout {
    pub(crate) latest: Option<LayoutSnapshot>,
    pub(crate) closed: bool,
}

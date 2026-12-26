use crate::shell::shell_state::session::persistence::save::layout_snapshot::LayoutSnapshot;

#[derive(Debug, Default)]
pub(crate) struct PendingLayout {
    pub(crate) latest: Option<LayoutSnapshot>,
    pub(crate) closed: bool,
}

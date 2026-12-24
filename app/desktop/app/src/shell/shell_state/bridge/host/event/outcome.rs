use std::path::PathBuf;

use panehost::HostEvent;
use protocol::{CommandId, PaneId};

use crate::panes::surface::content::source::pane_toast_change::PaneToastChange;
use crate::panes::surface::editor::document::document_request;
use crate::shell::shell_state::bridge::host::event::slot_requests::SlotRequests;

#[derive(Debug, Default, PartialEq)]
pub(crate) struct Outcome {
    pub(crate) titles_changed: bool,
    pub(crate) dirty_changed: bool,
    pub(crate) hover: Vec<(PaneId, bool)>,
    pub(crate) focused: Vec<PaneId>,
    pub(crate) opens: Vec<layout::Command>,
    pub(crate) commands: Vec<(PaneId, CommandId)>,
    pub(crate) pages: Vec<(PaneId, String)>,
    pub(crate) loaded: Vec<PaneId>,
    pub(crate) picks: Vec<(PaneId, browser::PageUpdate)>,
    pub(crate) settings: Vec<(protocol::SettingKey, serde_json::Value)>,
    pub(crate) pointer: Option<(PaneId, f64, f64)>,
    pub(crate) mounted: Vec<PaneId>,
    pub(crate) documents: Vec<document_request::DocumentRequest>,
    pub(crate) heights: Vec<(PaneId, u32)>,
    pub(crate) toasts: Vec<PaneToastChange>,
    pub(crate) dropped: Vec<(PaneId, Vec<PathBuf>)>,
    pub(crate) modal: Vec<HostEvent>,
    pub(crate) asked: Vec<HostEvent>,
    pub(crate) slots: SlotRequests,
    pub(crate) closes: Vec<PaneId>,
}

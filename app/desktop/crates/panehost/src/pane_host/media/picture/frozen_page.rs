use std::sync::Arc;

use webview::{Bounds, Snapshot};

use crate::pane_host::media::picture::ticket::Ticket;
use crate::pane_host::reconcile::VisiblePane;

#[derive(Debug, Clone, PartialEq)]
pub struct FrozenPage {
    pub at: VisiblePane,
    pub hole: Option<Bounds>,
    pub ticket: Ticket,
    pub shot: Arc<Snapshot>,
    pub settled: bool,
}

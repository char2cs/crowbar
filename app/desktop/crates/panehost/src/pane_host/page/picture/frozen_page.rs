use std::sync::Arc;

use webview::{Bounds, ParentWindow, Snapshot};

use crate::pane_host::page::picture::ticket::Ticket;
use crate::pane_host::reconcile::VisiblePane;

#[derive(Debug, Clone, PartialEq)]
pub struct FrozenPage {
    pub at: VisiblePane,
    pub window: ParentWindow,
    pub hole: Option<Bounds>,
    pub ticket: Ticket,
    pub shot: Arc<Snapshot>,
    pub settled: bool,
}

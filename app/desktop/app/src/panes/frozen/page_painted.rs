use panehost::Ticket;
use protocol::PaneId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct PagePainted {
    pub(crate) pane: PaneId,
    pub(crate) ticket: Ticket,
}

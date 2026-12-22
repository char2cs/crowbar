use protocol::PaneId;
use webview::Snapshot;

use crate::pane_host::media::picture::ticket::Ticket;

#[derive(Debug)]
pub enum PageNotice {
    Captured {
        pane: PaneId,
        ticket: Ticket,
        shot: Option<Snapshot>,
    },
    Revealed {
        pane: PaneId,
        ticket: Ticket,
    },
}

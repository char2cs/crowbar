use async_channel::Sender;
use protocol::PaneId;

use crate::daemon::stream::Ends;
use crate::terminal_sessions::Report;

#[derive(Debug, Clone)]
pub struct Connection {
    pub pane: PaneId,
    pub ends: Ends,
    pub reports: Sender<Report>,
}

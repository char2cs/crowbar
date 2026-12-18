use std::sync::Arc;

use tokio::sync::watch;

use crate::peer::shell::TabCommands;
use crate::peer::shell::TabSummary;
use crate::peer::wait::Replies;

#[derive(Debug, Clone)]
pub struct PeerSession {
    pub tabs: watch::Receiver<Vec<TabSummary>>,
    pub commands: Arc<dyn TabCommands>,
    pub replies: Arc<Replies>,
}

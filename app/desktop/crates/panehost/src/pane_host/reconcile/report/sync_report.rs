use crate::error::Error;
use crate::pane_host::slot::HostEvent;

#[derive(Debug, Default)]
pub struct SyncReport {
    pub events: Vec<HostEvent>,
    pub failure: Option<Error>,
}

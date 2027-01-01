use std::sync::Arc;
use std::time::Duration;

use protocol::DaemonTransport;

use crate::model::live::OutcomeSink;

pub(crate) struct FleetWiring<'a> {
    pub(crate) transport: &'a Arc<dyn DaemonTransport>,
    pub(crate) outcome: OutcomeSink,
    pub(crate) longest_wait: Duration,
}

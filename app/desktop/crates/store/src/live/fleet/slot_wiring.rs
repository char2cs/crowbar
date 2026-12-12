use std::sync::Arc;

use protocol::DaemonTransport;
use tokio::runtime::Handle;

use crate::extensions::HostExtensionSet;

pub(crate) struct SlotWiring<'a> {
    pub(crate) transport: &'a Arc<dyn DaemonTransport>,
    pub(crate) extensions: &'a HostExtensionSet,
    pub(crate) handle: &'a Handle,
}

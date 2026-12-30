use protocol::HostId;

use crate::transport::remote::link::host_link::HostLink;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HostEvent {
    pub host: HostId,
    pub link: HostLink,
}

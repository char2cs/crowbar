use protocol::HostId;

use crate::host::hosts::Endpoint;

#[derive(Debug, Clone, Copy)]
pub struct Sighting<'a> {
    pub fingerprint: &'a str,
    pub addresses: &'a [Endpoint],
    pub awaited: Option<&'a HostId>,
}

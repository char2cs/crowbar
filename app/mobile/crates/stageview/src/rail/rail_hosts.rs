use sidebar::{Host, HostId};

#[derive(Debug, Clone, PartialEq, Default)]
pub struct RailHosts {
    pub hosts: Vec<Host>,
    pub chosen: Option<HostId>,
}

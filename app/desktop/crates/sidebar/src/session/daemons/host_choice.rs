use crate::session::daemons::host::Host;
use crate::session::daemons::host_id::HostId;

pub trait HostChoice {
    fn hosts(&self) -> Vec<Host>;
    fn shown_host(&self) -> Option<HostId>;
}

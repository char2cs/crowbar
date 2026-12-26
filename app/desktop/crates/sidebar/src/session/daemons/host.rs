use crate::session::daemons::host_id::HostId;
use crate::session::daemons::host_kind::HostKind;
use crate::session::daemons::status::HostState;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Host {
    pub id: HostId,
    pub name: String,
    pub kind: HostKind,
    pub state: HostState,
    pub endpoint: Option<String>,
}

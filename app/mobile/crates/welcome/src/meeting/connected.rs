use protocol::HostId;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Connected {
    pub(crate) host: HostId,
    pub(crate) name: String,
}

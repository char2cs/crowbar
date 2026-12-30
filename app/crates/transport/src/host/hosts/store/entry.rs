use protocol::HostId;
use serde::{Deserialize, Serialize};

use crate::host::hosts::known_host::KnownHost;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub(crate) struct Entry {
    pub(crate) id: HostId,
    #[serde(flatten)]
    pub(crate) host: KnownHost,
}

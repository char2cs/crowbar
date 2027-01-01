use std::sync::Arc;

use protocol::HostId;

use crate::host::hosts::HostRegistry;
use crate::transport::{Credential, TokenStore};

pub(crate) struct Book {
    pub(crate) registry: Arc<HostRegistry>,
    pub(crate) tokens: Arc<dyn TokenStore>,
    pub(crate) host_id: HostId,
    pub(crate) held: Option<Credential>,
}

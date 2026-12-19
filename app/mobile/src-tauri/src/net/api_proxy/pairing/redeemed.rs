use crate::host::token::Credential;
use crate::net::api_proxy::channel::Channel;

pub(super) struct Redeemed {
    pub(super) credential: Credential,
    pub(super) client_id: String,
    pub(super) channel: Channel,
}

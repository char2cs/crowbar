mod error;
mod host;
mod proxy;
mod relay;
mod transport;

pub use error::Error;
pub use host::hosts::{Endpoint, HostRegistry, KnownHost};
pub use host::pairing::{
    Joined, LinkError, LinkPairRequest, PairRequest, PairingLink, greet_remote_host, pair_by_link,
    pair_remote_host, probe_fingerprint,
};
pub use host::recognition::recognized_host;
pub use host::sighting::Sighting;
pub use proxy::response::{
    DAEMON_UNAVAILABLE, HOST_IDENTITY_CHANGED, HOST_UNREACHABLE, KEY_REFUSED, NO_CREDENTIAL,
    NO_HOST_NAMED, PROXY_HEADER, UNKNOWN_HOST, marker_of,
};
pub use relay::{
    Acceptor, ExactOrigins, IDLE_SUBPROTOCOL_PREFIX, OriginPolicy, RELAY_SUBPROTOCOL, Relay,
    RelayConfig, TOKEN_SUBPROTOCOL_PREFIX,
};
pub use transport::{
    CachedTokenStore, EXTENSION_HEADER, HostEvent, HostLink, Keychain, MemoryTokenStore, ReadError,
    ShellTransport, SocketLocator, StreamAccess, TextStream, TokenStore, Transport, fingerprint_of,
    local_get,
};

#[cfg(feature = "os-keychain")]
pub use transport::OsKeychain;

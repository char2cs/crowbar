use tokio_tungstenite::WebSocketStream;

use crate::transport::channel::async_stream::BoxedStream;
use crate::transport::remote::Attempt;

pub(crate) type UpstreamSocket = WebSocketStream<BoxedStream>;

type OnLost = Box<dyn FnOnce() + Send>;

pub(crate) struct OpenedStream {
    pub(crate) socket: UpstreamSocket,
    pub(crate) on_lost: OnLost,
}

impl OpenedStream {
    pub(crate) fn lasting(socket: UpstreamSocket) -> Self {
        Self {
            socket,
            on_lost: Box::new(|| {}),
        }
    }

    pub(crate) fn losable(
        socket: UpstreamSocket,
        attempt: Attempt,
    ) -> Self {
        Self {
            socket,
            on_lost: Box::new(move || attempt.lost()),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use protocol::HostId;
    use tokio::io::duplex;
    use tokio_tungstenite::tungstenite::protocol::Role;
    use tokio_util::sync::CancellationToken;

    use super::*;
    use crate::host::hosts::{Endpoint, HostRegistry};
    use crate::transport::HostLink;
    use crate::transport::remote::link::HostLinks;

    const PIPE_BYTES: usize = 64;

    async fn socket() -> UpstreamSocket {
        let (near, _) = duplex(PIPE_BYTES);
        let near: BoxedStream = Box::new(near);
        WebSocketStream::from_raw_socket(near, Role::Client, None).await
    }

    #[tokio::test]
    async fn only_a_stream_to_a_host_tells_that_it_was_lost() {
        let host = HostId::new("host-1").unwrap();
        let registry = Arc::new(HostRegistry::in_memory());
        let endpoint = Endpoint::parse("a.local:1").unwrap();
        registry.insert_blocking(host.clone(), endpoint).unwrap();
        let links = Arc::new(HostLinks::new(registry));
        let attempt = Attempt::start(Arc::clone(&links), host.clone(), CancellationToken::new());
        (OpenedStream::lasting(socket().await).on_lost)();
        assert_eq!(links.standing(&host).link, None);
        (OpenedStream::losable(socket().await, attempt).on_lost)();
        assert_eq!(links.standing(&host).link, Some(HostLink::Reconnecting));
    }
}

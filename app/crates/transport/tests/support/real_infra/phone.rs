use std::sync::Arc;

use protocol::{
    DaemonRequest, DaemonResponse, DaemonTransport, HostId, HttpMethod, PaneId, PaneOrigin,
    RelayScope, RequestTarget,
};
use tokio::net::TcpStream;
use tokio_tungstenite::tungstenite::client::IntoClientRequest;
use tokio_tungstenite::tungstenite::http::header::{HeaderValue, ORIGIN, SEC_WEBSOCKET_PROTOCOL};
use tokio_tungstenite::{WebSocketStream, client_async};
use transport::{
    Error, ExactOrigins, HostRegistry, Joined, LinkPairRequest, MemoryTokenStore, PairingLink,
    RELAY_SUBPROTOCOL, Relay, RelayConfig, ShellTransport, StreamAccess, TOKEN_SUBPROTOCOL_PREFIX,
    TokenStore, Transport, pair_by_link,
};

type Built<T> = Result<T, Box<dyn std::error::Error>>;

pub(crate) type Page = WebSocketStream<TcpStream>;

const PAGE_ORIGIN: &str = "crowbar://app";

pub(crate) struct Phone {
    pub(crate) registry: Arc<HostRegistry>,
    pub(crate) tokens: Arc<dyn TokenStore>,
    pub(crate) transport: Arc<Transport>,
    pub(crate) relay: Arc<Relay>,
    pub(crate) shell: ShellTransport,
}

impl Phone {
    pub(crate) fn start() -> Built<Self> {
        let tokens = Arc::new(MemoryTokenStore::default());
        Self::knowing(HostRegistry::in_memory(), tokens)
    }

    pub(crate) fn knowing(
        hosts: HostRegistry,
        tokens: Arc<dyn TokenStore>,
    ) -> Built<Self> {
        let registry = Arc::new(hosts);
        let transport = Transport::remote_only(Arc::clone(&registry), Arc::clone(&tokens));
        let transport = Arc::new(transport);
        let origins = ExactOrigins::new(vec![PAGE_ORIGIN.to_owned()], "crowbar-ext://{extension}");
        let config = RelayConfig::default();
        let relay = Relay::start(Arc::clone(&transport), Arc::new(origins), config)?;
        let relay = Arc::new(relay);
        let shell = ShellTransport::new(
            tokio::runtime::Handle::current(),
            Arc::clone(&transport),
            Arc::clone(&relay) as Arc<dyn StreamAccess>,
        );
        Ok(Self {
            registry,
            tokens,
            transport,
            relay,
            shell,
        })
    }

    pub(crate) async fn pair(
        &self,
        link: &PairingLink,
    ) -> Result<String, Error> {
        Ok(self.join(link).await?.accept())
    }

    pub(crate) async fn join(
        &self,
        link: &PairingLink,
    ) -> Result<Joined, Error> {
        let request = LinkPairRequest {
            host_id: "host-1",
            link,
            name: "test phone",
        };
        pair_by_link(&self.registry, &self.tokens, &request).await
    }

    pub(crate) async fn ask(
        &self,
        method: &str,
        path: &str,
    ) -> Built<DaemonResponse> {
        self.ask_host("host-1", method, path).await
    }

    pub(crate) async fn ask_host(
        &self,
        host: &str,
        method: &str,
        path: &str,
    ) -> Built<DaemonResponse> {
        let (answer, answered) = tokio::sync::oneshot::channel();
        let request = DaemonRequest::new(
            HostId::new(host)?,
            PaneOrigin::Core,
            HttpMethod::new(method)?,
            RequestTarget::new(path)?,
        );
        let respond = Box::new(move |result| {
            answer.send(result).ok();
        });
        self.shell.request(request, respond);
        Ok(answered.await??)
    }

    pub(crate) async fn open_page(
        &self,
        path: &str,
    ) -> Built<Page> {
        let scope = RelayScope::new(HostId::new("host-1")?, PaneId::new("p1")?, PaneOrigin::Core);
        let relay = self.shell.relay_endpoint(&scope)?;
        let mut request = format!("{}{path}", relay.url()).into_client_request()?;
        let protocols = format!(
            "{RELAY_SUBPROTOCOL}, {TOKEN_SUBPROTOCOL_PREFIX}{}",
            relay.token()
        );
        let headers = request.headers_mut();
        headers.insert(ORIGIN, HeaderValue::from_static(PAGE_ORIGIN));
        headers.insert(SEC_WEBSOCKET_PROTOCOL, HeaderValue::from_str(&protocols)?);
        let stream = TcpStream::connect(self.relay.addr()).await?;
        Ok(client_async(request, stream).await?.0)
    }
}

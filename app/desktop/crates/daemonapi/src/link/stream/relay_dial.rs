use std::sync::Arc;

use futures_util::stream::{SplitSink, SplitStream};
use futures_util::{SinkExt, StreamExt};
use protocol::{DaemonTransport, HostId, PaneId, PaneOrigin, RelayScope};
use tokio::io::{AsyncRead, AsyncWrite};
use tokio::net::TcpStream;
use tokio::sync::{mpsc, oneshot};
use tokio_tungstenite::tungstenite::Message;
use tokio_tungstenite::tungstenite::client::IntoClientRequest;
use tokio_tungstenite::tungstenite::http::HeaderValue;
use tokio_tungstenite::tungstenite::protocol::CloseFrame;
use tokio_tungstenite::{WebSocketStream, client_async};

use crate::error::{Error, Result};
use crate::link::stream::connection::Connection;
use crate::link::stream::dial::{Dial, Opening};
use crate::request::client::proxy_failure::stream_refusal;

const RELAY_SUBPROTOCOL: &str = "crowbar.relay.v1";
const TOKEN_PREFIX: &str = "crowbar.token.";
const STREAM_PATH: &str = "/v1/stream";
const QUEUE: usize = 1024;

pub struct RelayDial {
    transport: Arc<dyn DaemonTransport>,
    host: HostId,
    origin: String,
}

impl std::fmt::Debug for RelayDial {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("RelayDial")
            .field("host", &self.host)
            .field("origin", &self.origin)
            .finish_non_exhaustive()
    }
}

impl RelayDial {
    pub fn new(
        transport: Arc<dyn DaemonTransport>,
        host: HostId,
        origin: &str,
    ) -> Self {
        Self {
            transport,
            host,
            origin: origin.to_owned(),
        }
    }

    async fn connect(&self) -> Result<Connection> {
        let pane = PaneId::new("shell-sidebar").map_err(stream_error)?;
        let scope = RelayScope::new(self.host.clone(), pane, PaneOrigin::Core);
        let endpoint = self
            .transport
            .relay_endpoint(&scope)
            .map_err(stream_error)?;
        let address = endpoint.url().trim_start_matches("ws://").to_owned();
        let tcp = reached(&address)
            .await
            .map_err(|source| Error::Stream(format!("connect {address}: {source}")))?;
        let url = format!("{}{STREAM_PATH}", endpoint.url());
        handshake(tcp, (&url, &self.origin), endpoint.token()).await
    }
}

impl Dial for RelayDial {
    fn open(&self) -> Opening<'_> {
        Box::pin(self.connect())
    }
}

async fn reached(address: &str) -> std::io::Result<TcpStream> {
    let tcp = TcpStream::connect(address).await?;
    tcp.set_nodelay(true)?;
    Ok(tcp)
}

pub(crate) async fn handshake<S>(
    io: S,
    (url, origin): (&str, &str),
    token: &str,
) -> Result<Connection>
where
    S: AsyncRead + AsyncWrite + Unpin + Send + 'static,
{
    let mut request = url.into_client_request().map_err(stream_error)?;
    let protocols = format!("{RELAY_SUBPROTOCOL}, {TOKEN_PREFIX}{token}");
    let headers = request.headers_mut();
    headers.insert("sec-websocket-protocol", header(&protocols)?);
    headers.insert("origin", header(origin)?);
    let (socket, _) = client_async(request, io).await.map_err(stream_error)?;
    Ok(pump(socket))
}

fn header(value: &str) -> Result<HeaderValue> {
    HeaderValue::from_str(value).map_err(stream_error)
}

fn pump<S>(socket: WebSocketStream<S>) -> Connection
where
    S: AsyncRead + AsyncWrite + Unpin + Send + 'static,
{
    let (sink, stream) = socket.split();
    let (frames, incoming) = mpsc::channel(QUEUE);
    let (refusing, refusal) = oneshot::channel();
    let (outgoing, requests) = mpsc::unbounded_channel::<String>();
    tokio::spawn(forward_frames(stream, (frames, refusing)));
    tokio::spawn(forward_requests(sink, requests));
    Connection {
        incoming,
        outgoing,
        refusal,
    }
}

async fn forward_frames<S>(
    stream: SplitStream<WebSocketStream<S>>,
    (frames, refusing): (mpsc::Sender<String>, oneshot::Sender<Error>),
) where
    S: AsyncRead + AsyncWrite + Unpin,
{
    let farewell = heard_out(stream, &frames).await;
    let refusal = farewell.and_then(|frame| stream_refusal(STREAM_PATH, &frame.reason));
    if let Some(unheard) = refusal.and_then(|refusal| refusing.send(refusal).err()) {
        tracing::debug!(%unheard, "nobody asks why the stream was refused");
    }
}

async fn heard_out<S>(
    mut stream: SplitStream<WebSocketStream<S>>,
    frames: &mpsc::Sender<String>,
) -> Option<CloseFrame>
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    let mut farewell = None;
    while let Some(Ok(message)) = stream.next().await
        && is_heard(message, frames, &mut farewell).await
    {}
    farewell
}

async fn is_heard(
    message: Message,
    frames: &mpsc::Sender<String>,
    farewell: &mut Option<CloseFrame>,
) -> bool {
    if let Message::Close(said) = message {
        *farewell = said;
        return true;
    }
    if let Message::Text(text) = message {
        return frames.send(text.as_str().to_owned()).await.is_ok();
    }
    true
}

async fn forward_requests<S>(
    mut sink: SplitSink<WebSocketStream<S>, Message>,
    mut requests: mpsc::UnboundedReceiver<String>,
) where
    S: AsyncRead + AsyncWrite + Unpin,
{
    while let Some(text) = requests.recv().await
        && sink.send(Message::text(text)).await.is_ok()
    {}
}

fn stream_error(error: impl std::fmt::Display) -> Error {
    Error::Stream(error.to_string())
}

#[cfg(test)]
mod tests {
    use futures_util::{SinkExt, StreamExt};
    use tokio::io::{DuplexStream, duplex};
    use tokio_tungstenite::tungstenite::Message;
    use tokio_tungstenite::tungstenite::handshake::server::{
        Callback, ErrorResponse, Request, Response,
    };
    use tokio_tungstenite::tungstenite::protocol::frame::coding::CloseCode;

    use super::*;

    type Seen = (Option<HeaderValue>, Option<HeaderValue>);

    struct Record<'a>(&'a mut Option<Seen>);

    impl Callback for Record<'_> {
        fn on_request(
            self,
            request: &Request,
            mut response: Response,
        ) -> std::result::Result<Response, ErrorResponse> {
            *self.0 = Some((
                request.headers().get("origin").cloned(),
                request.headers().get("sec-websocket-protocol").cloned(),
            ));
            response.headers_mut().insert(
                "sec-websocket-protocol",
                HeaderValue::from_static(RELAY_SUBPROTOCOL),
            );
            Ok(response)
        }
    }

    async fn serve(io: DuplexStream) -> (Option<Seen>, Message) {
        let mut seen = None;
        let mut socket = tokio_tungstenite::accept_hdr_async(io, Record(&mut seen))
            .await
            .unwrap();
        socket
            .send(Message::text(r#"{"t":"ready","epoch":"e"}"#))
            .await
            .unwrap();
        let asked = socket.next().await.unwrap().unwrap();
        (seen, asked)
    }

    #[tokio::test]
    async fn the_handshake_offers_the_relay_subprotocols_and_pumps_text_both_ways() {
        let (client_io, server_io) = duplex(8192);
        let server = tokio::spawn(serve(server_io));
        let mut connection = handshake(
            client_io,
            ("ws://127.0.0.1:1/v1/stream", "crowbar://local"),
            "tok",
        )
        .await
        .unwrap();
        assert_eq!(
            connection.incoming.recv().await.as_deref(),
            Some(r#"{"t":"ready","epoch":"e"}"#)
        );
        connection
            .outgoing
            .send(r#"{"op":"sub","scope":"projects"}"#.into())
            .unwrap();
        let (seen, asked) = server.await.unwrap();
        let (origin, protocols) = seen.unwrap();
        assert_eq!(origin.unwrap(), "crowbar://local");
        assert_eq!(protocols.unwrap(), "crowbar.relay.v1, crowbar.token.tok");
        assert_eq!(
            asked.into_text().unwrap().as_str(),
            r#"{"op":"sub","scope":"projects"}"#
        );
    }

    async fn turn_away(
        server_io: DuplexStream,
        reason: &'static str,
    ) {
        let mut seen = None;
        let accepted = tokio_tungstenite::accept_hdr_async(server_io, Record(&mut seen));
        let farewell = CloseFrame {
            code: CloseCode::Error,
            reason: reason.into(),
        };
        let mut socket = accepted.await.unwrap();
        socket.close(Some(farewell)).await.unwrap();
    }

    async fn ended_with(reason: &'static str) -> Option<Error> {
        let (client_io, server_io) = duplex(8192);
        let server = tokio::spawn(turn_away(server_io, reason));
        let url = "ws://127.0.0.1:1/v1/stream";
        let opened = handshake(client_io, (url, "crowbar://local"), "tok");
        let mut connection = opened.await.unwrap();
        server.await.unwrap();
        assert_eq!(connection.incoming.recv().await, None);
        connection.refusal.await.ok()
    }

    type Farewell = (&'static str, Option<bool>);

    const FAREWELLS: [Farewell; 4] = [
        (protocol::KEY_REFUSED, Some(true)),
        (protocol::NO_CREDENTIAL, Some(true)),
        (protocol::HOST_UNREACHABLE, Some(false)),
        ("upstream closed", None),
    ];

    async fn each_says_why(cases: [Farewell; 4]) {
        for (reason, pairing_ended) in cases {
            let refusal = ended_with(reason).await;
            let told = refusal.as_ref().map(Error::pairing_ended);
            assert_eq!(told, pairing_ended, "{reason}: {refusal:?}");
        }
    }

    #[tokio::test]
    async fn a_relay_that_reached_no_daemon_says_why() {
        each_says_why(FAREWELLS).await;
    }

    #[tokio::test]
    async fn a_server_that_is_not_a_websocket_is_a_stream_error() {
        let (client_io, server_io) = duplex(1024);
        drop(server_io);
        let failed = handshake(
            client_io,
            ("ws://127.0.0.1:1/v1/stream", "crowbar://local"),
            "t",
        )
        .await;
        assert!(matches!(failed, Err(Error::Stream(_))));
    }

    #[tokio::test]
    #[ignore = "real-infra: connects on the loopback"]
    async fn a_small_message_waits_for_no_answer_to_the_one_before_it() {
        let listener = tokio::net::TcpListener::bind(("127.0.0.1", 0))
            .await
            .unwrap();
        let address = listener.local_addr().unwrap().to_string();
        assert!(reached(&address).await.unwrap().nodelay().unwrap());
    }
}

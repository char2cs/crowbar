use std::fmt::Write;
use std::sync::{Arc, Mutex};

use futures_util::{SinkExt, StreamExt};
use tokio::io::{AsyncRead, AsyncReadExt, AsyncWrite, AsyncWriteExt};
use tokio::sync::mpsc::{UnboundedReceiver, UnboundedSender};
use tokio_tungstenite::WebSocketStream;
use tokio_tungstenite::tungstenite::handshake::derive_accept_key;
use tokio_tungstenite::tungstenite::protocol::Role;

#[derive(Debug, Clone)]
pub(crate) struct Seen {
    pub(crate) method: String,
    pub(crate) target: String,
    pub(crate) headers: Vec<(String, String)>,
    pub(crate) body: Vec<u8>,
}

impl Seen {
    pub(crate) fn header(
        &self,
        name: &str,
    ) -> Option<&str> {
        self.headers
            .iter()
            .find(|(key, _)| key.eq_ignore_ascii_case(name))
            .map(|(_, value)| value.as_str())
    }
}

pub(crate) type Log = Arc<Mutex<Vec<Seen>>>;
pub(crate) type Reply = (u16, Vec<(String, String)>, String);
pub(crate) const NEVER_ANSWERS: u16 = 0;
pub(crate) const UPGRADES: u16 = 101;
pub(crate) type Handler = Arc<dyn Fn(&Seen) -> Reply + Send + Sync>;

pub(crate) fn telling(
    arrived: UnboundedSender<String>,
    handler: Handler,
) -> Handler {
    Arc::new(move |seen| {
        arrived.send(seen.target.clone()).ok();
        handler(seen)
    })
}

pub(crate) async fn arrival(
    arrived: &mut UnboundedReceiver<String>,
    wanted: &str,
) {
    while arrived.recv().await.is_some_and(|path| path != wanted) {}
}

async fn fill<S: AsyncRead + Unpin>(
    stream: &mut S,
    buffered: &mut Vec<u8>,
) -> Option<()> {
    let mut chunk = [0u8; 8192];
    let read = stream.read(&mut chunk).await.ok()?;
    if read == 0 {
        return None;
    }
    buffered.extend_from_slice(chunk.get(..read)?);
    Some(())
}

type Head = (String, String, Vec<(String, String)>);

fn parse_head(head: &str) -> Option<Head> {
    let mut lines = head.split("\r\n");
    let mut first = lines.next()?.split(' ');
    let (method, target) = (first.next()?.to_owned(), first.next()?.to_owned());
    let headers = lines
        .filter_map(|line| line.split_once(':'))
        .map(|(k, v)| (k.trim().to_owned(), v.trim().to_owned()))
        .collect();
    Some((method, target, headers))
}

fn head_end(buffered: &[u8]) -> Option<usize> {
    buffered
        .windows(4)
        .position(|w| w == b"\r\n\r\n")
        .map(|at| at + 4)
}

fn render_reply(
    status: u16,
    headers: Vec<(String, String)>,
    body: &str,
) -> String {
    let mut reply = format!("HTTP/1.1 {status} X\r\ncontent-length: {}\r\n", body.len());
    for (name, value) in headers {
        write!(reply, "{name}: {value}\r\n").ok();
    }
    reply.push_str("\r\n");
    reply.push_str(body);
    reply
}

async fn echo_frames<S: AsyncRead + AsyncWrite + Unpin>(
    stream: &mut S,
    seen: &Seen,
) {
    let key = derive_accept_key(
        seen.header("sec-websocket-key")
            .unwrap_or_default()
            .as_bytes(),
    );
    let head = format!(
        "HTTP/1.1 101 X\r\nupgrade: websocket\r\nconnection: upgrade\r\nsec-websocket-accept: {key}\r\n\r\n"
    );
    if stream.write_all(head.as_bytes()).await.is_err() {
        return;
    }
    let mut frames = WebSocketStream::from_raw_socket(stream, Role::Server, None).await;
    while let Some(Ok(frame)) = frames.next().await
        && frames.send(frame).await.is_ok()
    {}
}

async fn answer<S: AsyncRead + AsyncWrite + Unpin>(
    stream: &mut S,
    handler: &Handler,
    log: &Log,
    seen: Seen,
) -> bool {
    let (status, headers, body) = handler(&seen);
    if status == UPGRADES {
        echo_frames(stream, &seen).await;
        return false;
    }
    log.lock()
        .unwrap_or_else(std::sync::PoisonError::into_inner)
        .push(seen);
    if status == NEVER_ANSWERS {
        std::future::pending::<()>().await;
    }
    let reply = render_reply(status, headers, &body);
    stream.write_all(reply.as_bytes()).await.is_ok()
}

async fn read_request<S: AsyncRead + Unpin>(
    stream: &mut S,
    buffered: &mut Vec<u8>,
) -> Option<Seen> {
    while head_end(buffered).is_none() {
        fill(stream, buffered).await?;
    }
    let end = head_end(buffered)?;
    let (method, target, headers) = parse_head(&String::from_utf8_lossy(buffered.get(..end)?))?;
    let length = headers
        .iter()
        .find(|(k, _)| k.eq_ignore_ascii_case("content-length"))
        .and_then(|(_, v)| v.parse::<usize>().ok())
        .unwrap_or(0);
    while buffered.len() < end + length {
        fill(stream, buffered).await?;
    }
    let body = buffered.get(end..end + length)?.to_vec();
    buffered.drain(..end + length);
    Some(Seen {
        method,
        target,
        headers,
        body,
    })
}

pub(crate) async fn serve_http<S>(
    mut stream: S,
    handler: Handler,
    log: Log,
) where
    S: AsyncRead + AsyncWrite + Unpin,
{
    let mut buffered = Vec::new();
    while let Some(seen) = read_request(&mut stream, &mut buffered).await
        && answer(&mut stream, &handler, &log, seen).await
    {}
}

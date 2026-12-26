mod answer_event;
mod health;
mod journal_sink;
mod late;

use std::io::Write;
use std::path::PathBuf;
use std::process::ExitCode;

use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::{UnixListener, UnixStream};
use tokio::signal::unix::{Signal, SignalKind, signal};

use crate::answer_event::AnswerEvent;

const PATHS_QUERY: &str = "paths";
const NOISE_BYTES: usize = 1 << 20;
const NOISE_BYTE: u8 = 0xff;
const READ_BUFFER_BYTES: usize = 4096;
const EXIT_USAGE: u8 = 64;
const EXIT_BIND: u8 = 65;
const EXIT_NOISE: u8 = 66;
const EXIT_SIGNAL: u8 = 67;

fn socket_arg() -> Option<String> {
    let args: Vec<String> = std::env::args().collect();
    let host = args
        .iter()
        .position(|a| a == "--host")
        .and_then(|at| args.get(at + 1))?;
    host.strip_prefix("unix://").map(str::to_owned)
}

fn reply_body(
    head: &str,
    mode: &str,
    asked: u32,
    socket: &str,
) -> String {
    let body = Some(head)
        .filter(|head| head.starts_with(health::REQUEST))
        .map_or_else(|| "{}".to_owned(), |_| health::body(mode, asked, socket));
    format!(
        "HTTP/1.1 200 OK\r\ncontent-length: {}\r\nconnection: close\r\n\r\n{body}",
        body.len()
    )
}

async fn answer(
    mut stream: UnixStream,
    mode: &str,
    asked: &mut u32,
) {
    let mut buf = vec![0u8; READ_BUFFER_BYTES];
    let Ok(read) = stream.read(&mut buf).await else {
        return;
    };
    let head = String::from_utf8_lossy(buf.get(..read).unwrap_or_default()).into_owned();
    *asked += u32::from(head.starts_with(health::REQUEST));
    let socket = socket_arg();
    let unserved = late::unserved_reply(&head, mode, socket.as_deref());
    let socket = socket.unwrap_or_default();
    let reply = unserved.unwrap_or_else(|| reply_body(&head, mode, *asked, &socket));
    if let Err(error) = stream.write_all(reply.as_bytes()).await {
        journal_sink::emit(&AnswerEvent::ClientLeft { error: &error });
    }
}

async fn hold(stream: UnixStream) {
    let _held = stream;
    std::future::pending::<()>().await;
}

fn holds_connection(
    mode: &str,
    served: u32,
) -> bool {
    let stalls_now = mode == "stall" && served > 1;
    mode == "wedge" || stalls_now
}

async fn serve_one(
    listener: &UnixListener,
    mode: &str,
    served: u32,
    asked: &mut u32,
) -> Option<ExitCode> {
    let Ok((stream, _)) = listener.accept().await else {
        return Some(ExitCode::FAILURE);
    };
    if holds_connection(mode, served) {
        tokio::spawn(hold(stream));
        return None;
    }
    answer(stream, mode, asked).await;
    None
}

async fn serve(
    listener: UnixListener,
    mode: String,
) -> ExitCode {
    let mut served = 0u32;
    let mut asked = 0u32;
    let mut finished = None;
    while finished.is_none() {
        served += 1;
        finished = serve_one(&listener, &mode, served, &mut asked).await;
    }
    finished.unwrap_or(ExitCode::FAILURE)
}

fn noise_failed(mode: &str) -> bool {
    mode == "noisy"
        && std::io::stderr()
            .write_all(&vec![NOISE_BYTE; NOISE_BYTES])
            .is_err()
}

fn clear_stale_socket(path: &str) -> Result<(), rustix::io::Errno> {
    if std::os::unix::net::UnixStream::connect(path).is_ok() {
        return Err(rustix::io::Errno::ADDRINUSE);
    }
    match rustix::fs::unlink(path) {
        Err(rustix::io::Errno::NOENT) => Ok(()),
        other => other,
    }
}

fn deaf_to_term(mode: &str) -> std::io::Result<Option<Signal>> {
    if mode != "deaf" {
        return Ok(None);
    }
    signal(SignalKind::terminate()).map(Some)
}

fn answer_paths() -> ExitCode {
    let Some(home) = std::env::var_os("CROWBAR_HOME").map(PathBuf::from) else {
        return ExitCode::from(EXIT_USAGE);
    };
    let report = serde_json::json!({
        "home": home,
        "socket": home.join("d.sock"),
        "log": home.join("logs").join("daemon.log"),
    });
    writeln!(std::io::stdout(), "{report}").map_or(ExitCode::FAILURE, |()| ExitCode::SUCCESS)
}

#[tokio::main(flavor = "current_thread")]
async fn main() -> ExitCode {
    if std::env::args().nth(1).as_deref() == Some(PATHS_QUERY) {
        return answer_paths();
    }
    let mode = std::env::var("FAKE_DAEMON_MODE").unwrap_or_else(|_| "ok".to_owned());
    if mode == "crash" {
        return ExitCode::from(2);
    }
    let Some(path) = socket_arg() else {
        return ExitCode::from(EXIT_USAGE);
    };
    let Ok(_deaf) = deaf_to_term(&mode) else {
        return ExitCode::from(EXIT_SIGNAL);
    };
    if noise_failed(&mode) {
        return ExitCode::from(EXIT_NOISE);
    }
    if let Err(error) = clear_stale_socket(&path) {
        tracing::debug!("stale socket {path}: {error}");
        return ExitCode::from(EXIT_BIND);
    }
    let Ok(listener) = UnixListener::bind(&path) else {
        return ExitCode::from(EXIT_BIND);
    };
    late::tell_listening(&path);
    serve(listener, mode).await
}

use std::time::Duration;

use futures_util::stream::SplitStream;
use futures_util::StreamExt;
use tokio::io::{AsyncRead, AsyncWrite};
use tokio::sync::oneshot;
use tokio::task::JoinHandle;
use tokio::time::error::Elapsed;
use tokio::time::timeout;
use tokio_tungstenite::tungstenite::{Error as WsError, Message};
use tokio_tungstenite::WebSocketStream;

use crate::net::ws_bridge::connection::manager::{retire_generation, Connections};
use crate::net::ws_bridge::connection::step::Step;
use crate::net::ws_bridge::stream::frame::{Frame, WS_CLOSE_SENTINEL};
use crate::net::ws_bridge::stream::frame_sink::FrameSink;

type Read = Result<Option<Result<Message, WsError>>, Elapsed>;

pub(in crate::net::ws_bridge) struct Session<T, S> {
    pub(in crate::net::ws_bridge) read: SplitStream<WebSocketStream<T>>,
    pub(in crate::net::ws_bridge) on_message: S,
    pub(in crate::net::ws_bridge) cancelled: oneshot::Receiver<()>,
    pub(in crate::net::ws_bridge) writer_dead: oneshot::Receiver<()>,
    pub(in crate::net::ws_bridge) idle: Option<Duration>,
    pub(in crate::net::ws_bridge) connections: Connections,
    pub(in crate::net::ws_bridge) conn_id: String,
    pub(in crate::net::ws_bridge) generation: u64,
    pub(in crate::net::ws_bridge) writer: JoinHandle<()>,
}

async fn read_next<T>(
    read: &mut SplitStream<WebSocketStream<T>>,
    idle: Option<Duration>,
) -> Read
where
    T: AsyncRead + AsyncWrite + Unpin,
{
    match idle {
        Some(limit) => timeout(limit, read.next()).await,
        None => Ok(read.next().await),
    }
}

fn forward<S: FrameSink>(
    sink: &S,
    read: Read,
) -> Step {
    match read {
        Ok(Some(Ok(Message::Text(text)))) => {
            sink.send(Frame::Text(text.to_string()));
            Step::Continue
        },
        Ok(Some(Ok(Message::Binary(bytes)))) => {
            sink.send(Frame::Binary(bytes.to_vec()));
            Step::Continue
        },
        Ok(Some(Ok(_))) => Step::Continue,
        Ok(Some(Err(error))) => {
            log::debug!("ws bridge: the daemon stream failed: {error}");
            Step::DaemonClosed
        },
        Ok(None) => Step::DaemonClosed,
        Err(elapsed) => {
            log::debug!("ws bridge: the daemon stream went idle: {elapsed}");
            Step::DaemonClosed
        },
    }
}

fn writer_ended(result: Result<(), oneshot::error::RecvError>) -> Step {
    result.map_or(Step::Cancelled, |()| Step::DaemonClosed)
}

impl<T, S> Session<T, S>
where
    T: AsyncRead + AsyncWrite + Unpin + Send + 'static,
    S: FrameSink,
{
    pub(in crate::net::ws_bridge) async fn serve(mut self) {
        let daemon_closed = self.pump().await == Step::DaemonClosed;
        let Self {
            read,
            on_message,
            connections,
            conn_id,
            generation,
            writer,
            ..
        } = self;
        drop(read);
        if daemon_closed {
            retire_generation(&connections, &conn_id, generation);
        }
        if let Err(error) = writer.await {
            log::debug!("ws bridge: writer task ended abnormally: {error}");
        }
        if daemon_closed {
            on_message.send(Frame::Text(WS_CLOSE_SENTINEL.to_owned()));
        }
    }

    async fn pump(&mut self) -> Step {
        loop {
            match self.step().await {
                Step::Continue => {},
                step => return step,
            }
        }
    }

    async fn step(&mut self) -> Step {
        let next = read_next(&mut self.read, self.idle);
        tokio::select! {
            _ = &mut self.cancelled => Step::Cancelled,
            writer_result = &mut self.writer_dead => writer_ended(writer_result),
            frame = next => forward(&self.on_message, frame),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::bridge_fakes::{describe, frames};
    use std::future::pending;

    async fn read_for(kind: &str) -> Read {
        match kind {
            "text" => Ok(Some(Ok(Message::Text("hi".into())))),
            "binary" => Ok(Some(Ok(Message::Binary(vec![0u8, 240].into())))),
            "ping" => Ok(Some(Ok(Message::Ping(vec![1u8].into())))),
            "error" => Ok(Some(Err(WsError::ConnectionClosed))),
            "end" => Ok(None),
            _ => {
                timeout(
                    Duration::from_millis(1),
                    pending::<Option<Result<Message, WsError>>>(),
                )
                .await
            },
        }
    }

    #[tokio::test(start_paused = true)]
    async fn forward_relays_data_frames_and_ends_on_close_error_or_idle() {
        forward_relays_data_frames_and_ends_on_c_run().await;
    }

    async fn forward_relays_data_frames_and_ends_on_c_run() {
        type Case = (&'static str, Step, &'static str);
        const CASES: &[Case] = &[
            ("text", Step::Continue, "text:hi"),
            ("binary", Step::Continue, "binary:[0, 240]"),
            ("ping", Step::Continue, ""),
            ("error", Step::DaemonClosed, ""),
            ("end", Step::DaemonClosed, ""),
            ("idle", Step::DaemonClosed, ""),
        ];
        for (kind, verdict, sent) in CASES {
            let (sink, mut received) = frames();
            let outcome = forward(&sink, read_for(kind).await);
            let got = received
                .try_recv()
                .map(|f| describe(&f))
                .unwrap_or_default();
            assert_eq!(outcome, *verdict, "{kind}");
            assert_eq!(got, *sent, "{kind}");
        }
    }

    fn report_death(reporter: oneshot::Sender<()>) {
        reporter.send(()).unwrap();
    }

    type WriterCase = (fn(oneshot::Sender<()>), Step);

    #[tokio::test]
    async fn a_writer_that_reported_its_death_closes_and_one_dropped_cancels() {
        every_writer_end_has_its_verdict().await;
    }

    async fn every_writer_end_has_its_verdict() {
        const CASES: &[WriterCase] = &[
            (report_death, Step::DaemonClosed),
            (drop::<oneshot::Sender<()>>, Step::Cancelled),
        ];
        for (end, verdict) in CASES {
            let (reporter, writer_dead) = oneshot::channel();
            end(reporter);
            assert_eq!(writer_ended(writer_dead.await), *verdict);
        }
    }
}

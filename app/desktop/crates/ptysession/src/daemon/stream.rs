mod attachment;
pub(crate) mod dial;
mod recovery;
mod unsaid;
mod wire;

pub use attachment::Ends;
pub(crate) use attachment::{Attachment, End};
pub(crate) use dial::{CONNECT_TIMEOUT, Dial, header, stream_error, tcp_dial, within};
pub(crate) use recovery::{Reconnect, recover};

use std::ops::ControlFlow;
use std::pin::pin;

use async_channel::{Receiver, Sender};
use futures_util::future::{ready, select};
use futures_util::stream::{SplitSink, SplitStream};
use futures_util::{SinkExt, Stream, StreamExt};
use terminal::{ClientMessage, DaemonFrame};
use tokio::io::{AsyncRead, AsyncWrite};
use tokio_tungstenite::WebSocketStream;
use tokio_tungstenite::tungstenite::Message;

use crate::daemon::stream::unsaid::Unsaid;
use crate::daemon::stream::wire::{frame_of, message_of};

pub(crate) async fn pump<S>(
    socket: WebSocketStream<S>,
    ends: Ends,
    unsaid: &Unsaid,
) -> End
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    let (sink, stream) = socket.split();
    let incoming = pin!(deliver_frames(stream, ends.frames, unsaid));
    let outgoing = pin!(send_messages(sink, ends.messages, unsaid));
    select(incoming, outgoing).await.factor_first().0
}

async fn deliver_frames<S>(
    stream: SplitStream<WebSocketStream<S>>,
    frames: Sender<DaemonFrame>,
    unsaid: &Unsaid,
) -> End
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    let decoded = stream
        .take_while(|message| ready(!matches!(message, Ok(Message::Close(_)))))
        .filter_map(|message| ready(message.ok().and_then(|m| frame_of(&m))))
        .inspect(|_| unsaid.heard());
    match relay(decoded, &frames).await {
        ControlFlow::Break(end) => end,
        ControlFlow::Continue(()) => End::Lost,
    }
}

async fn relay(
    mut decoded: impl Stream<Item = DaemonFrame> + Unpin,
    frames: &Sender<DaemonFrame>,
) -> ControlFlow<End> {
    while let Some(frame) = decoded.next().await {
        deliver(frame, frames).await?;
    }
    ControlFlow::Continue(())
}

async fn deliver(
    frame: DaemonFrame,
    frames: &Sender<DaemonFrame>,
) -> ControlFlow<End> {
    let exited = matches!(frame, DaemonFrame::Exit(_));
    if frames.send(frame).await.is_err() {
        return ControlFlow::Break(End::ViewGone);
    }
    if exited {
        return ControlFlow::Break(End::Exited);
    }
    ControlFlow::Continue(())
}

async fn send_messages<S>(
    mut sink: SplitSink<WebSocketStream<S>, Message>,
    messages: Receiver<ClientMessage>,
    unsaid: &Unsaid,
) -> End
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    unsaid.gather(&messages);
    let mut is_open = true;
    while is_open && say_all(&mut sink, unsaid).await.is_ok() {
        is_open = unsaid.wait_for_more(&messages).await;
    }
    if is_open {
        return End::Lost;
    }
    End::ViewGone
}

async fn say_all<S>(
    sink: &mut SplitSink<WebSocketStream<S>, Message>,
    unsaid: &Unsaid,
) -> tokio_tungstenite::tungstenite::Result<()>
where
    S: AsyncRead + AsyncWrite + Unpin,
{
    while let Some(message) = unsaid.next() {
        sink.send(message_of(&message)).await?;
        unsaid.sent();
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use async_channel::unbounded;
    use tokio::io::{AsyncWriteExt as _, DuplexStream, duplex};
    use tokio_tungstenite::tungstenite::protocol::Role;
    use tokio_tungstenite::{accept_async, client_async};

    use super::*;

    const PIPE: usize = 64 * 1024;

    async fn serve_greeting(far: DuplexStream) -> Message {
        let mut daemon = accept_async(far).await.unwrap();
        let greeting = Message::binary(vec![0, b'h', b'i']);
        daemon.send(greeting).await.unwrap();
        daemon.next().await.unwrap().unwrap()
    }

    async fn serve_close(far: DuplexStream) {
        let mut daemon = accept_async(far).await.unwrap();
        daemon.close(None).await.unwrap();
    }

    async fn pump_all(
        socket: WebSocketStream<DuplexStream>,
        ends: Ends,
    ) -> End {
        pump(socket, ends, &Unsaid::default()).await
    }

    #[tokio::test]
    async fn output_reaches_the_view_and_keystrokes_reach_the_daemon() {
        let (near, far) = duplex(PIPE);
        let server = tokio::spawn(serve_greeting(far));
        let (socket, _) = client_async("ws://terminal/ws", near).await.unwrap();
        let (frames, view_frames) = unbounded();
        let (view_messages, messages) = unbounded();
        tokio::spawn(pump_all(socket, Ends { frames, messages }));
        view_messages
            .send(ClientMessage::Input("ls".into()))
            .await
            .unwrap();
        assert_eq!(
            view_frames.recv().await.unwrap(),
            DaemonFrame::Output(b"hi".to_vec())
        );
        let received = server.await.unwrap();
        assert!(
            received.to_text().unwrap().contains("ls"),
            "keystrokes sent"
        );
    }

    #[tokio::test]
    async fn a_closed_stream_ends_the_pump() {
        let (near, far) = duplex(PIPE);
        let server = tokio::spawn(serve_close(far));
        let (socket, _) = client_async("ws://terminal/ws", near).await.unwrap();
        let (frames, _view_frames) = unbounded();
        let (_view_messages, messages) = unbounded();
        let end = pump_all(socket, Ends { frames, messages }).await;
        server.await.unwrap();
        assert_eq!(end, End::Lost);
    }

    async fn serve_exit(far: DuplexStream) {
        let mut daemon = accept_async(far).await.unwrap();
        let exit = Message::text(r#"{"type":"exit","code":0}"#);
        daemon.send(exit).await.unwrap();
        while daemon.next().await.is_some() {}
    }

    #[derive(Debug, Clone, Copy)]
    enum View {
        Kept,
        Dropped,
    }

    const CASES: [(View, End); 2] = [(View::Kept, End::Exited), (View::Dropped, End::ViewGone)];

    async fn end_of_stream(view: View) -> End {
        let (near, far) = duplex(PIPE);
        tokio::spawn(serve_exit(far));
        let (socket, _) = client_async("ws://terminal/ws", near).await.unwrap();
        let (frames, view_frames) = unbounded();
        let (view_messages, messages) = unbounded();
        let keep = matches!(view, View::Kept).then_some((view_frames, view_messages));
        let end = pump_all(socket, Ends { frames, messages }).await;
        drop(keep);
        end
    }

    async fn check_all() {
        for (view, expected) in CASES {
            assert_eq!(end_of_stream(view).await, expected, "{view:?}");
        }
    }

    #[tokio::test]
    async fn the_end_of_a_stream_says_whether_the_session_or_only_the_connection_ended() {
        check_all().await;
    }
    async fn type_when_heard(
        (frames, messages): (&Receiver<DaemonFrame>, &Sender<ClientMessage>),
        typed: ClientMessage,
    ) {
        frames.recv().await.unwrap();
        messages.try_send(typed).unwrap();
    }

    #[tokio::test]
    async fn a_key_that_finds_the_connection_broken_is_not_lost() {
        let (reader, mut daemon) = duplex(PIPE);
        let (writer, unread) = duplex(PIPE);
        drop(unread);
        let broken = tokio::io::join(reader, writer);
        let socket = WebSocketStream::from_raw_socket(broken, Role::Client, None).await;
        daemon.write_all(&[0x82, 2, 1, b'$']).await.unwrap();
        let (frames, view_frames) = unbounded();
        let (view_messages, messages) = unbounded();
        let (ends, unsaid) = (Ends { frames, messages }, Unsaid::default());
        let typed = ClientMessage::Input("l".into());
        let typing = type_when_heard((&view_frames, &view_messages), typed.clone());
        let (end, ()) = tokio::join!(pump(socket, ends, &unsaid), typing);
        assert_eq!((end, unsaid.next()), (End::Lost, Some(typed)));
    }
}

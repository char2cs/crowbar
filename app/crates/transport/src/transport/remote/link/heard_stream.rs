use std::io;
use std::pin::Pin;
use std::task::{Context, Poll};

use tokio::io::{AsyncRead, AsyncWrite, ReadBuf};

use crate::transport::remote::link::heard::Heard;

#[derive(Debug)]
pub(crate) struct HeardStream<S> {
    stream: S,
    heard: Heard,
}

impl<S> HeardStream<S> {
    pub(crate) fn new(
        stream: S,
        heard: Heard,
    ) -> Self {
        Self { stream, heard }
    }
}

impl<S: AsyncRead + Unpin> AsyncRead for HeardStream<S> {
    fn poll_read(
        mut self: Pin<&mut Self>,
        cx: &mut Context<'_>,
        buffer: &mut ReadBuf<'_>,
    ) -> Poll<io::Result<()>> {
        let before = buffer.filled().len();
        let read = Pin::new(&mut self.stream).poll_read(cx, buffer);
        if buffer.filled().len() > before {
            self.heard.note();
        }
        read
    }
}

impl<S: AsyncWrite + Unpin> AsyncWrite for HeardStream<S> {
    fn poll_write(
        mut self: Pin<&mut Self>,
        cx: &mut Context<'_>,
        bytes: &[u8],
    ) -> Poll<io::Result<usize>> {
        Pin::new(&mut self.stream).poll_write(cx, bytes)
    }

    fn poll_flush(
        mut self: Pin<&mut Self>,
        cx: &mut Context<'_>,
    ) -> Poll<io::Result<()>> {
        Pin::new(&mut self.stream).poll_flush(cx)
    }

    fn poll_shutdown(
        mut self: Pin<&mut Self>,
        cx: &mut Context<'_>,
    ) -> Poll<io::Result<()>> {
        Pin::new(&mut self.stream).poll_shutdown(cx)
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use tokio::io::{AsyncReadExt, AsyncWriteExt, DuplexStream, duplex};
    use tokio::time::{Instant, sleep};

    use super::*;
    use crate::transport::remote::link::SILENCE_LIMIT;

    const SOME_TIME: Duration = Duration::from_secs(4);

    async fn talk(
        mut stream: HeardStream<DuplexStream>,
        mut far: DuplexStream,
    ) {
        far.write_all(b"word").await.unwrap();
        sleep(SOME_TIME).await;
        stream.read_exact(&mut [0u8; 4]).await.unwrap();
        sleep(SOME_TIME).await;
        stream.write_all(b"back").await.unwrap();
        std::future::pending::<()>().await;
    }

    #[tokio::test(start_paused = true)]
    async fn what_arrives_is_heard_and_what_is_sent_is_not() {
        let (near, far) = duplex(16);
        let heard = Heard::default();
        let stream = HeardStream::new(near, heard.clone());
        let began = Instant::now();
        assert!(heard.unless_silent(talk(stream, far)).await.is_none());
        assert_eq!(began.elapsed(), SOME_TIME + SILENCE_LIMIT);
    }
}

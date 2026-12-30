use std::future::Future;
use std::io;
use std::pin::Pin;
use std::task::{Context, Poll};

use tokio::io::{AsyncRead, AsyncWrite, ReadBuf};
use tokio_util::sync::{CancellationToken, WaitForCancellationFutureOwned};

pub(crate) struct EraStream<S> {
    stream: S,
    over: Pin<Box<WaitForCancellationFutureOwned>>,
}

impl<S> EraStream<S> {
    pub(crate) fn new(
        stream: S,
        era: CancellationToken,
    ) -> Self {
        Self {
            stream,
            over: Box::pin(era.cancelled_owned()),
        }
    }

    fn check_open(
        &mut self,
        cx: &mut Context<'_>,
    ) -> io::Result<()> {
        if self.over.as_mut().poll(cx).is_ready() {
            return Err(io::Error::from(io::ErrorKind::ConnectionAborted));
        }
        Ok(())
    }
}

impl<S: AsyncRead + Unpin> AsyncRead for EraStream<S> {
    fn poll_read(
        mut self: Pin<&mut Self>,
        cx: &mut Context<'_>,
        buffer: &mut ReadBuf<'_>,
    ) -> Poll<io::Result<()>> {
        self.check_open(cx)?;
        Pin::new(&mut self.stream).poll_read(cx, buffer)
    }
}

impl<S: AsyncWrite + Unpin> AsyncWrite for EraStream<S> {
    fn poll_write(
        mut self: Pin<&mut Self>,
        cx: &mut Context<'_>,
        bytes: &[u8],
    ) -> Poll<io::Result<usize>> {
        self.check_open(cx)?;
        Pin::new(&mut self.stream).poll_write(cx, bytes)
    }

    fn poll_flush(
        mut self: Pin<&mut Self>,
        cx: &mut Context<'_>,
    ) -> Poll<io::Result<()>> {
        self.check_open(cx)?;
        Pin::new(&mut self.stream).poll_flush(cx)
    }

    fn poll_shutdown(
        mut self: Pin<&mut Self>,
        cx: &mut Context<'_>,
    ) -> Poll<io::Result<()>> {
        self.check_open(cx)?;
        Pin::new(&mut self.stream).poll_shutdown(cx)
    }
}

#[cfg(test)]
mod tests {
    use tokio::io::{AsyncReadExt, AsyncWriteExt, duplex};

    use super::*;

    const PIPE_BYTES: usize = 16;

    #[tokio::test]
    async fn bytes_cross_both_ways_until_the_era_ends() {
        let (near, mut far) = duplex(PIPE_BYTES);
        let mut stream = EraStream::new(near, CancellationToken::new());
        stream.write_all(b"ping").await.unwrap();
        let mut heard = [0u8; 4];
        far.read_exact(&mut heard).await.unwrap();
        far.write_all(b"pong").await.unwrap();
        stream.read_exact(&mut heard).await.unwrap();
        assert_eq!(&heard, b"pong");
    }

    #[tokio::test]
    async fn a_read_that_waits_on_a_silent_peer_ends_with_the_era() {
        let (near, _silent) = duplex(PIPE_BYTES);
        let era = CancellationToken::new();
        let mut stream = EraStream::new(near, era.clone());
        let mut heard = [0u8; 4];
        let (read, ()) = tokio::join!(stream.read(&mut heard), async { era.cancel() });
        assert_eq!(read.unwrap_err().kind(), io::ErrorKind::ConnectionAborted);
        let write = stream.write_all(b"late").await;
        assert_eq!(write.unwrap_err().kind(), io::ErrorKind::ConnectionAborted);
    }
}

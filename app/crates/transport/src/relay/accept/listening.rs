use std::io;
use std::net::Ipv4Addr;
use std::sync::Arc;

use tokio::net::TcpListener;
use tokio::task::{JoinError, JoinHandle};
use tokio_util::sync::CancellationToken;

use crate::relay::accept::accept_loop::accept_loop;
use crate::relay::accept::acceptor::Acceptor;
use crate::relay::state::State;

const ANY_PORT: u16 = 0;

pub(crate) struct Listening {
    stop: CancellationToken,
    accepting: JoinHandle<()>,
}

impl Listening {
    pub(crate) fn start(
        acceptor: impl Acceptor,
        state: &Arc<State>,
    ) -> Self {
        let stop = state.shutdown.child_token();
        let accepting = accept_loop(acceptor, Arc::clone(state), stop.clone());
        Self {
            stop,
            accepting: tokio::spawn(accepting),
        }
    }

    pub(crate) async fn close(&mut self) {
        self.stop.cancel();
        if self.accepting.is_finished() {
            return;
        }
        if let Err(error) = (&mut self.accepting).await {
            tell_ended_badly(&error);
        }
    }
}

pub(crate) async fn bind_any() -> io::Result<TcpListener> {
    TcpListener::bind((Ipv4Addr::LOCALHOST, ANY_PORT)).await
}

pub(crate) fn bind_at_once() -> io::Result<TcpListener> {
    let listener = std::net::TcpListener::bind((Ipv4Addr::LOCALHOST, ANY_PORT))?;
    listener.set_nonblocking(true)?;
    TcpListener::from_std(listener)
}

pub(crate) async fn bind_near(port: u16) -> io::Result<TcpListener> {
    match TcpListener::bind((Ipv4Addr::LOCALHOST, port)).await {
        Ok(listener) => Ok(listener),
        Err(taken) => {
            tell_moved(port, &taken);
            bind_any().await
        },
    }
}

fn tell_ended_badly(error: &JoinError) {
    tracing::debug!("the relay's listener ended badly: {error}");
}

fn tell_moved(
    port: u16,
    taken: &io::Error,
) {
    tracing::debug!("the relay's port {port} is taken, using another: {taken}");
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    #[ignore = "real-infra: binds loopback TCP ports"]
    async fn a_port_is_taken_again_when_free_and_replaced_when_not() {
        let first = bind_any().await.unwrap();
        let port = first.local_addr().unwrap().port();
        let elsewhere = bind_near(port).await.unwrap();
        assert_ne!(elsewhere.local_addr().unwrap().port(), port);
        drop(first);
        let again = bind_near(port).await.unwrap();
        assert_eq!(again.local_addr().unwrap().port(), port);
    }
}

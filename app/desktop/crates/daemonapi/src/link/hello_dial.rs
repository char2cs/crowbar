use std::sync::Arc;

use crate::error::Result;
use protocol::Handshake;

use crate::link::hello::update_required_refusal;
use crate::link::stream::{Connection, Dial, Opening};
use crate::request::client::Client;

pub struct HelloDial {
    client: Client,
    inner: Arc<dyn Dial>,
}

impl std::fmt::Debug for HelloDial {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("HelloDial")
            .field("client", &self.client)
            .finish_non_exhaustive()
    }
}

impl HelloDial {
    pub fn new(
        client: Client,
        inner: Arc<dyn Dial>,
    ) -> Self {
        Self { client, inner }
    }

    async fn admit(&self) -> Result<Connection> {
        match self.client.hello().await? {
            Handshake::Welcomed(_) => self.inner.open().await,
            Handshake::UpdateRequired => Err(update_required_refusal()),
        }
    }
}

impl Dial for HelloDial {
    fn open(&self) -> Opening<'_> {
        Box::pin(self.admit())
    }
}

#[cfg(test)]
mod tests {
    use std::sync::atomic::{AtomicUsize, Ordering};

    use protocol::HostId;

    use super::*;
    use crate::error::Error;
    use crate::fake_daemon::FakeDaemon;

    const HELLO: (&str, &str) = (
        "GET",
        "/v1/hello?client-revision=1&features=pane-modal,constraints",
    );

    struct Counting(AtomicUsize);

    impl Dial for Counting {
        fn open(&self) -> Opening<'_> {
            self.0.fetch_add(1, Ordering::SeqCst);
            Box::pin(std::future::ready(Err(Error::Stream("opened".into()))))
        }
    }

    fn opened(
        daemon: &Arc<FakeDaemon>,
        inner: &Arc<Counting>,
    ) -> Error {
        let host = HostId::new("lab").unwrap();
        let client = Client::new(Arc::<FakeDaemon>::clone(daemon), host);
        let dial = HelloDial::new(client, Arc::<Counting>::clone(inner));
        tokio::runtime::Builder::new_current_thread()
            .build()
            .unwrap()
            .block_on(dial.open())
            .unwrap_err()
    }

    #[test]
    fn a_host_inside_the_window_is_dialled_and_any_other_is_not() {
        let welcoming = FakeDaemon::shared();
        let hello = r#"{"min-client-revision":1,"features":[]}"#;
        welcoming.ok(HELLO.0, HELLO.1, hello);
        let outdated = FakeDaemon::shared();
        outdated.answer(HELLO, 200, "<html></html>");
        let cases = [
            (welcoming, "daemon api: stream: opened", 1),
            (outdated, "Update Crowbar on this host", 0),
        ];
        for (daemon, words, dialled) in cases {
            let inner = Arc::new(Counting(AtomicUsize::new(0)));
            let error = opened(&daemon, &inner);
            assert_eq!(error.to_string(), words);
            assert_eq!(inner.0.load(Ordering::SeqCst), dialled, "{words}");
            assert_eq!(daemon.seen().len(), 1, "only the hello went to the host");
        }
    }
}

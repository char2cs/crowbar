use std::sync::Arc;
use std::time::Duration;

use daemonapi::{Connection, Dial, Frame};
use serde_json::json;
use tokio::task::JoinHandle;

use crate::error::{Error, Result};
use crate::extensions::runtime::follow::change_feed::change::Change;
use crate::extensions::runtime::follow::change_feed::next::Next;
use crate::extensions::runtime::follow::handshake::announcement::Announcement;
use crate::extensions::runtime::host::host_extensions::HostExtensions;

const SCOPE: &str = "spaces";
const RESYNC: &str = "resync";
const RETRY: Duration = Duration::from_secs(3);

pub(crate) struct Follower {
    extensions: Arc<HostExtensions>,
    dial: Arc<dyn Dial>,
}

impl Follower {
    pub(crate) fn new(
        extensions: Arc<HostExtensions>,
        dial: Arc<dyn Dial>,
    ) -> Self {
        Self { extensions, dial }
    }

    pub(crate) async fn start(self) -> Result<JoinHandle<()>> {
        let connection = self.open().await?;
        Ok(tokio::spawn(self.follow(connection)))
    }

    async fn open(&self) -> Result<Connection> {
        let connection = self.dial.open().await?;
        let request = json!({"op": "sub", "scope": SCOPE}).to_string();
        connection
            .outgoing
            .send(request)
            .map_err(|error| Error::Stream(format!("subscribe: {error}")))?;
        self.extensions.connect().await?;
        Ok(connection)
    }

    async fn follow(
        self,
        first: Connection,
    ) {
        let mut connection = first;
        loop {
            self.listen(connection).await;
            connection = self.reopen().await;
        }
    }

    async fn reopen(&self) -> Connection {
        loop {
            match self.retry().await {
                Ok(connection) => return connection,
                Err(error) => tracing::debug!(%error, "the extension stream could not be reopened"),
            }
        }
    }

    async fn retry(&self) -> Result<Connection> {
        tokio::time::sleep(RETRY).await;
        self.open().await
    }

    async fn listen(
        &self,
        mut connection: Connection,
    ) {
        loop {
            match self.step(&mut connection).await {
                Next::Keep => (),
                Next::Reopen => return,
            }
        }
    }

    async fn step(
        &self,
        connection: &mut Connection,
    ) -> Next {
        match connection.incoming.recv().await {
            Some(text) => self.heard(&text).await,
            None => Next::Reopen,
        }
    }

    async fn heard(
        &self,
        text: &str,
    ) -> Next {
        let Ok(frame) = Frame::decode(text) else {
            return Next::Keep;
        };
        if resyncs(&frame) {
            return Next::Reopen;
        }
        if let Some(change) = Announcement::change(text) {
            self.apply(change).await;
        }
        Next::Keep
    }

    async fn apply(
        &self,
        change: Change,
    ) {
        let applied = self.extensions.hear(change).await;
        applied.unwrap_or_else(|error| {
            tracing::warn!(%error, "an extension change could not be applied");
        });
    }
}

fn resyncs(frame: &Frame) -> bool {
    matches!(frame, Frame::Closed { scope, reason, .. } if scope == SCOPE && reason == RESYNC)
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use daemonapi::{Client, Connection, FakeDaemon};
    use protocol::{DaemonTransport, HostId};

    use super::*;
    use crate::extensions::runtime::follow::change_feed::changed::Changed;
    use crate::extensions::test_support::peer::{Peer, pair};
    use crate::extensions::test_support::scripted_dial::ScriptedDial;

    const CONTRIBUTIONS: &str =
        r#"{"extensions":[{"id":"git","name":"Git","uiDigest":"sha256:ab"}]}"#;
    const REINSTALLED: &str =
        r#"{"extensions":[{"id":"git","name":"Git","uiDigest":"sha256:cd"}]}"#;
    const RECORDS: &str = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#;
    const CHANGE: &str = concat!(
        r#"{"t":"signal","scope":"spaces","kind":"extension.changed","#,
        r#""data":{"id":"git","state":"installed","version":"1.0.0"}}"#,
    );
    const RESYNCED: &str = r#"{"t":"closed","scope":"spaces","reason":"resync"}"#;

    fn serve(
        daemon: &FakeDaemon,
        contributions: &str,
    ) {
        daemon.ok("GET", "/v1/extensions/contributions", contributions);
        daemon.ok("GET", "/v1/extensions", RECORDS);
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
    }

    async fn started(
        connections: Vec<Connection>
    ) -> (Arc<HostExtensions>, Arc<FakeDaemon>, JoinHandle<()>) {
        let daemon = FakeDaemon::shared();
        serve(&daemon, CONTRIBUTIONS);
        let transport: Arc<dyn DaemonTransport> = Arc::<FakeDaemon>::clone(&daemon);
        let client = Client::new(transport, HostId::new("lab").unwrap());
        let extensions = Arc::new(HostExtensions::new(client, Changed::new(|_| ())));
        let dial = Arc::new(ScriptedDial::of(connections));
        let follower = Follower::new(Arc::clone(&extensions), dial);
        let following = follower.start().await.unwrap();
        (extensions, daemon, following)
    }

    async fn until_idle() {
        tokio::time::sleep(Duration::from_millis(1)).await;
    }

    async fn send_all(
        peer: &Peer,
        frames: [&str; 3],
    ) {
        for text in frames {
            peer.frames.send(text.to_owned()).await.unwrap();
        }
    }

    fn digest(extensions: &HostExtensions) -> String {
        extensions.entries().remove(0).ui_digest
    }

    fn contribution_reads(daemon: &FakeDaemon) -> usize {
        daemon
            .seen()
            .iter()
            .filter(|seen| seen.path == "/v1/extensions/contributions")
            .count()
    }

    async fn assert_resubscribes(
        peer: &mut Peer,
        daemon: &FakeDaemon,
    ) {
        let subscribed = peer.requests.recv().await.unwrap();
        assert!(subscribed.contains(r#""op":"sub""#), "{subscribed}");
        until_idle().await;
        assert_eq!(contribution_reads(daemon), 2);
    }

    #[test]
    fn only_a_resync_of_the_subscribed_scope_ends_the_stream() {
        let closed = |scope: &str, reason: &str| {
            Frame::decode(&format!(
                r#"{{"t":"closed","scope":"{scope}","reason":"{reason}"}}"#
            ))
            .unwrap()
        };
        let cases = [
            (SCOPE, RESYNC, true),
            (SCOPE, "gone", false),
            ("files", RESYNC, false),
        ];
        for (scope, reason, ends) in cases {
            assert_eq!(resyncs(&closed(scope, reason)), ends, "{scope} {reason}");
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_signal_refetches_that_extension_and_the_stream_stays_open() {
        let (first, peer) = pair();
        let (extensions, daemon, _following) = started(vec![first]).await;
        assert_eq!(digest(&extensions), "sha256:ab");
        serve(&daemon, REINSTALLED);
        peer.frames.send(CHANGE.to_owned()).await.unwrap();
        until_idle().await;
        assert_eq!(digest(&extensions), "sha256:cd");
        assert_eq!(contribution_reads(&daemon), 2);
    }

    #[tokio::test(start_paused = true)]
    async fn a_resync_reopens_the_stream_subscribes_again_and_reads_the_registry_again() {
        let (first, peer) = pair();
        let (second, mut second_peer) = pair();
        let (extensions, daemon, _following) = started(vec![first, second]).await;
        serve(&daemon, REINSTALLED);
        peer.frames.send(RESYNCED.to_owned()).await.unwrap();
        assert_resubscribes(&mut second_peer, &daemon).await;
        assert_eq!(digest(&extensions), "sha256:cd");
    }

    #[tokio::test(start_paused = true)]
    async fn the_end_of_the_stream_reopens_it_and_subscribes_again() {
        let (first, peer) = pair();
        let (second, mut second_peer) = pair();
        let (extensions, daemon, _following) = started(vec![first, second]).await;
        serve(&daemon, REINSTALLED);
        drop(peer);
        assert_resubscribes(&mut second_peer, &daemon).await;
        assert_eq!(digest(&extensions), "sha256:cd");
    }

    #[tokio::test(start_paused = true)]
    async fn a_bad_frame_is_skipped_and_the_next_signal_still_applies() {
        let (first, peer) = pair();
        let (extensions, daemon, _following) = started(vec![first]).await;
        serve(&daemon, REINSTALLED);
        send_all(&peer, ["not a frame", r#"{"t":"signal"}"#, CHANGE]).await;
        until_idle().await;
        assert_eq!(digest(&extensions), "sha256:cd");
        assert_eq!(contribution_reads(&daemon), 2);
    }
}

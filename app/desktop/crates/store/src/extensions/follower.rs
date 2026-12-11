use std::sync::Arc;
use std::time::Duration;

use daemonapi::{Connection, Dial, Frame};
use serde_json::json;
use tokio::task::JoinHandle;

use crate::error::{Error, Result};
use crate::extensions::change::Change;
use crate::extensions::host_extensions::HostExtensions;
use crate::extensions::next::Next;

const SCOPE: &str = "spaces";
const CHANGED: &str = "extension.changed";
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
        if let Some(change) = changed(frame) {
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

fn changed(frame: Frame) -> Option<Change> {
    match frame {
        Frame::Signal {
            kind,
            data: Some(data),
            ..
        } if kind == CHANGED => serde_json::from_value(data).ok(),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn frame(text: &str) -> Frame {
        Frame::decode(text).unwrap()
    }

    #[test]
    fn only_an_extension_change_with_its_cursor_and_id_is_a_change() {
        let signal = |kind: &str, data: &str| {
            frame(&format!(
                r#"{{"t":"signal","scope":"spaces","kind":"{kind}","data":{data}}}"#
            ))
        };
        let cases = [
            (
                signal(CHANGED, r#"{"cursor":4,"id":"git"}"#),
                Some((4, "git")),
            ),
            (signal(CHANGED, r#"{"id":"git"}"#), None),
            (
                signal("decorations.changed", r#"{"cursor":4,"id":"git"}"#),
                None,
            ),
            (
                frame(r#"{"t":"signal","scope":"spaces","kind":"extension.changed"}"#),
                None,
            ),
            (frame(r#"{"t":"ready","epoch":"e"}"#), None),
        ];
        for (frame, expected) in cases {
            let heard = changed(frame).map(|change| (change.cursor, change.id));
            assert_eq!(heard, expected.map(|(cursor, id)| (cursor, id.to_owned())));
        }
    }

    #[test]
    fn only_a_resync_of_the_subscribed_scope_ends_the_stream() {
        let closed = |scope: &str, reason: &str| {
            frame(&format!(
                r#"{{"t":"closed","scope":"{scope}","reason":"{reason}"}}"#
            ))
        };
        assert!(resyncs(&closed(SCOPE, RESYNC)));
        assert!(!resyncs(&closed(SCOPE, "gone")));
        assert!(!resyncs(&closed("files", RESYNC)));
    }
}

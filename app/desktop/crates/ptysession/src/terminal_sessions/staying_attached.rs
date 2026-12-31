use async_channel::Sender;
use futures_util::SinkExt as _;
use tokio_tungstenite::client_async;
use tokio_tungstenite::tungstenite::client::IntoClientRequest;

use crate::daemon::rest::SessionPaths;
use crate::daemon::stream::Attachment;
use crate::daemon::stream::End;
use crate::daemon::stream::Reconnect;
use crate::daemon::stream::message_of;
use crate::daemon::stream::pump;
use crate::daemon::stream::recover;
use crate::daemon::stream::{header, stream_error, within};
use crate::error::Result;
use crate::journal_sink::emit;
use crate::terminal_sessions::terminal_session_event::TerminalSessionEvent;
use crate::terminal_sessions::{Report, TerminalSessions, report};

const RELAY_SUBPROTOCOL: &str = "crowbar.relay.v1";
const TOKEN_PREFIX: &str = "crowbar.token.";

impl TerminalSessions {
    pub(super) async fn keep_attached(
        &self,
        target: (&SessionPaths, &str),
        attachment: &Attachment,
        reports: &Sender<Report>,
    ) -> End {
        let mut reconnect = Reconnect::default();
        let mut ended = self.round(target, attachment, &mut reconnect).await;
        while ended.is_none() {
            report(reports, Report::Reattaching).await;
            ended = self.round(target, attachment, &mut reconnect).await;
        }
        ended.unwrap_or(End::Lost)
    }

    async fn round(
        &self,
        target: (&SessionPaths, &str),
        attachment: &Attachment,
        reconnect: &mut Reconnect,
    ) -> Option<End> {
        let outcome = self.stream(target, attachment, reconnect).await;
        let reason = match outcome {
            Ok(End::Lost) => {
                reconnect.lost();
                "the connection dropped".to_owned()
            },
            Ok(end) => return Some(end),
            Err(error) => error.to_string(),
        };
        emit(&TerminalSessionEvent::StreamLost { reason: &reason });
        if !recover(&attachment.ends, reconnect, &reason).await {
            return Some(End::Lost);
        }
        self.unlisted(target).await
    }

    async fn unlisted(
        &self,
        (base, session): (&SessionPaths, &str),
    ) -> Option<End> {
        let live = self.rest.live(base).await.ok()?;
        (!live.iter().any(|listed| listed == session)).then_some(End::Gone)
    }

    async fn stream(
        &self,
        (base, session): (&SessionPaths, &str),
        attachment: &Attachment,
        reconnect: &Reconnect,
    ) -> Result<End> {
        let endpoint = self
            .rest
            .transport
            .relay_endpoint(&attachment.scope)
            .map_err(stream_error)?;
        let address = endpoint.url().trim_start_matches("ws://").to_owned();
        let tcp = within((self.dial)(address)).await?;
        let url = format!("{}{}", endpoint.url(), base.stream_path(session));
        let mut request = url.into_client_request().map_err(stream_error)?;
        let protocols = format!("{RELAY_SUBPROTOCOL}, {TOKEN_PREFIX}{}", endpoint.token());
        let headers = request.headers_mut();
        headers.insert("sec-websocket-protocol", header(&protocols)?);
        headers.insert("origin", header(&self.origin)?);
        let (mut socket, _) = within(client_async(request, tcp)).await?;
        for message in reconnect.still_to_say(&attachment.ends.messages) {
            let said = socket.send(message_of(&message)).await;
            said.map_err(stream_error)?;
        }
        Ok(pump(socket, attachment.ends.clone()).await)
    }
}

#[cfg(test)]
mod tests {
    use crate::daemon::rest::Binding;
    use crate::terminal_sessions::Report;
    use crate::test_support::{
        CREATED, NONE_LISTED, View, all_reports, daemon, daemon_answering, memory_dial,
        serve_then_drop, sessions,
    };

    #[tokio::test]
    async fn a_stream_that_comes_back_is_told() {
        let (dial, accepted) = memory_dial();
        let server = tokio::spawn(serve_then_drop(accepted));
        let view = View::open(&sessions(&daemon(), dial), Binding::Create);
        assert_eq!(view.all_output().await, "ok");
        server.await.unwrap();
        let told = all_reports(&view.reports).await;
        assert_eq!(told, [Report::Bound("s1".into()), Report::Reattaching]);
    }

    #[tokio::test]
    async fn a_session_the_daemon_stops_listing_while_its_stream_is_down_is_gone() {
        let (dial, accepted) = memory_dial();
        let daemon = daemon_answering(CREATED, NONE_LISTED);
        let server = tokio::spawn(serve_then_drop(accepted));
        let view = View::open(&sessions(&daemon, dial), Binding::Create);
        let told = all_reports(&view.reports).await;
        server.abort();
        assert_eq!(told, [Report::Bound("s1".into()), Report::Gone]);
        let seen = daemon.seen.lock().unwrap().clone();
        assert_eq!(
            seen,
            [
                "POST /v1/threads/c1/terminals",
                "GET /v1/threads/c1/terminals"
            ],
            "not killed"
        );
    }
}

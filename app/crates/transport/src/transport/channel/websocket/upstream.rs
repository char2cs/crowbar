use http::StatusCode;
use http::header::AUTHORIZATION;
use protocol::{HostId, PaneOrigin};
use tokio_tungstenite::client_async_with_config;
use tokio_tungstenite::tungstenite::Error as WsError;
use tokio_tungstenite::tungstenite::client::IntoClientRequest;
use tokio_tungstenite::tungstenite::protocol::WebSocketConfig;

use crate::error::Error;
use crate::host::hosts::Target;
use crate::transport::Transport;
use crate::transport::access_scope::stamp_extension_header;
use crate::transport::channel::async_stream::BoxedStream;
use crate::transport::channel::websocket::opened_stream::{OpenedStream, UpstreamSocket};
use crate::transport::channel::websocket::upstream_request::UpstreamRequest;
use crate::transport::local::connect_once;
use crate::transport::remote::until_one_era;

pub(crate) fn ws_config(max_message: usize) -> WebSocketConfig {
    WebSocketConfig::default()
        .max_message_size(Some(max_message))
        .max_frame_size(Some(max_message))
}

fn upgrade_request(
    origin: &PaneOrigin,
    path_and_query: &str,
) -> Result<http::Request<()>, Error> {
    let mut request = format!("ws://localhost{path_and_query}")
        .into_client_request()
        .map_err(Error::websocket)?;
    stamp_extension_header(request.headers_mut(), origin);
    Ok(request)
}

async fn upgrade(
    request: http::Request<()>,
    stream: BoxedStream,
    max_message: usize,
) -> Result<UpstreamSocket, WsError> {
    let config = ws_config(max_message);
    let (socket, _response) = client_async_with_config(request, stream, Some(config)).await?;
    Ok(socket)
}

fn refused_with(error: &WsError) -> Option<StatusCode> {
    match error {
        WsError::Http(answer) => Some(answer.status()),
        _ => None,
    }
}

fn unopened(error: WsError) -> Error {
    if refused_with(&error) == Some(StatusCode::UNAUTHORIZED) {
        return Error::KeyRefused;
    }
    Error::websocket(error)
}

impl Transport {
    pub(crate) async fn open_stream(
        &self,
        wanted: &UpstreamRequest,
    ) -> Result<OpenedStream, Error> {
        let request = upgrade_request(&wanted.origin, &wanted.path_and_query)?;
        match &wanted.target {
            Target::Local => {
                let socket = connect_once(self.local.locator()?).await?;
                let opened = upgrade(request, Box::new(socket), wanted.max_message).await;
                Ok(OpenedStream::lasting(opened.map_err(unopened)?))
            },
            Target::Remote(host) => {
                until_one_era(|| self.open_remote(host, request.clone(), wanted.max_message)).await
            },
        }
    }

    async fn open_remote(
        &self,
        host: &HostId,
        mut request: http::Request<()>,
        max_message: usize,
    ) -> Option<Result<OpenedStream, Error>> {
        let reached = match self.remote.reach(host).await {
            Ok(reached) => reached,
            Err(error) => return Some(Err(error)),
        };
        let mut attempt = reached.attempt;
        request
            .headers_mut()
            .insert(AUTHORIZATION, reached.authorization);
        let upgraded = upgrade(request, reached.stream, max_message).await;
        if upgraded.is_err() && attempt.era().is_cancelled() {
            return None;
        }
        let status = upgraded
            .as_ref()
            .map_or_else(refused_with, |_| Some(StatusCode::SWITCHING_PROTOCOLS));
        let upgraded = upgraded.map_err(unopened);
        match (status, &upgraded) {
            (Some(status), _) => attempt.answered(status),
            (None, Err(error)) => attempt.failed(error),
            (None, Ok(_)) => {},
        }
        Some(upgraded.map(|socket| OpenedStream::losable(socket, attempt)))
    }
}

#[cfg(test)]
mod tests {
    use protocol::ExtensionId;

    use super::*;
    use crate::transport::access_scope::EXTENSION_HEADER;

    #[test]
    fn the_daemon_is_told_which_extension_opened_the_stream_and_core_streams_carry_nothing() {
        let acme = PaneOrigin::Extension(ExtensionId::new("acme").unwrap());
        let extension = upgrade_request(&acme, "/v1/ext/acme/stream?x=1").unwrap();
        assert_eq!(extension.headers()[EXTENSION_HEADER], "acme");
        assert_eq!(
            extension.uri().path_and_query().unwrap().as_str(),
            "/v1/ext/acme/stream?x=1"
        );
        let core = upgrade_request(&PaneOrigin::Core, "/v1/terminals/t1/stream").unwrap();
        assert!(core.headers().get(EXTENSION_HEADER).is_none());
    }

    #[test]
    fn an_unparsable_target_is_refused_before_anything_is_dialled() {
        assert!(upgrade_request(&PaneOrigin::Core, "/v1/a b").is_err());
    }
}

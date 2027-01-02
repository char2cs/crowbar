use http::{Request, Response, StatusCode, header};
use protocol::{HostId, is_hello};

use crate::error::Error;
use crate::proxy::journal_sink::emit;
use crate::proxy::response::{
    ANSWER_LOST, Forwarded, error_response, marked_response, proxy_answer,
};
use crate::transport::channel::http_conn::{exchange, is_idempotent_read};
use crate::transport::remote::link::{SILENCE_LIMIT, until_one_era};
use crate::transport::remote::remote_event::RemoteEvent;
use crate::transport::remote::remote_hosts::{REMOTE_BODY_LIMIT, RemoteHosts};

impl RemoteHosts {
    pub(crate) async fn forward(
        &self,
        host: &HostId,
        request: Request<Vec<u8>>,
    ) -> Forwarded {
        if !is_hello(request.uri().path()) {
            return self.forward_to_the_end(host, request).await;
        }
        let asked = self.forward_to_the_end(host, request);
        let answered = self.heard(host).unless_silent(asked).await;
        answered.unwrap_or_else(|| proxy_answer(refusal(&fell_silent(host))))
    }

    async fn forward_to_the_end(
        &self,
        host: &HostId,
        request: Request<Vec<u8>>,
    ) -> Forwarded {
        if !is_idempotent_read(request.method()) {
            let sent = self.forward_once(host, request).await;
            return sent.unwrap_or_else(|| proxy_answer(cut_off(host)));
        }
        until_one_era(|| self.forward_once(host, request.clone())).await
    }

    async fn forward_once(
        &self,
        host: &HostId,
        mut request: Request<Vec<u8>>,
    ) -> Option<Forwarded> {
        let reached = match self.reach(host).await {
            Ok(reached) => reached,
            Err(error) => return Some(proxy_answer(refusal(&error))),
        };
        request
            .headers_mut()
            .insert(header::AUTHORIZATION, reached.authorization);
        let answer = exchange(reached.stream, request, REMOTE_BODY_LIMIT).await;
        let is_cut = !matches!(answer, Ok(_) | Err(Error::TooLarge));
        if is_cut && reached.era.is_cancelled() {
            return None;
        }
        Some(answer.or_else(|error| proxy_answer(exchange_failure(&error))))
    }
}

fn fell_silent(host: &HostId) -> Error {
    Error::HostUnreachable(format!("{host} was silent for {SILENCE_LIMIT:?}"))
}

fn cut_off(host: &HostId) -> Response<Vec<u8>> {
    let words = format!("the connection to {host} was given up before it answered");
    marked_response(StatusCode::SERVICE_UNAVAILABLE, ANSWER_LOST, &words)
}

fn exchange_failure(error: &Error) -> Response<Vec<u8>> {
    if matches!(error, Error::TooLarge) {
        return error_response(StatusCode::BAD_GATEWAY, "remote response too large");
    }
    emit(&RemoteEvent::ExchangeFailed { error });
    marked_response(StatusCode::BAD_GATEWAY, ANSWER_LOST, "crowbar proxy error")
}

fn refusal(error: &Error) -> Response<Vec<u8>> {
    let status = match error {
        Error::HostUnreachable(_) | Error::LocalNetworkClosed { .. } => {
            StatusCode::SERVICE_UNAVAILABLE
        },
        Error::UnknownHost(_) | Error::IdentityChanged(_) => StatusCode::BAD_GATEWAY,
        Error::NoCredential | Error::KeyRefused => StatusCode::UNAUTHORIZED,
        _ => StatusCode::INTERNAL_SERVER_ERROR,
    };
    match error.marker() {
        Some(marker) => marked_response(status, marker, &error.to_string()),
        None => error_response(status, &error.to_string()),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::proxy::response::{
        HOST_IDENTITY_CHANGED, HOST_UNREACHABLE, KEY_REFUSED, NO_CREDENTIAL, UNKNOWN_HOST,
        marker_of,
    };

    type Case = (Error, u16, Option<&'static str>);

    #[test]
    fn each_failure_is_answered_with_its_status_and_a_marker_the_page_can_act_on() {
        let cases: [Case; 5] = [
            (
                Error::HostUnreachable("down".into()),
                503,
                Some(HOST_UNREACHABLE),
            ),
            (
                Error::IdentityChanged("changed".into()),
                502,
                Some(HOST_IDENTITY_CHANGED),
            ),
            (Error::NoCredential, 401, Some(NO_CREDENTIAL)),
            (Error::KeyRefused, 401, Some(KEY_REFUSED)),
            (
                Error::UnknownHost(HostId::new("host-1").unwrap()),
                502,
                Some(UNKNOWN_HOST),
            ),
        ];
        for (error, status, marker) in cases {
            let answer = refusal(&error);
            assert_eq!(answer.status(), status, "{error}");
            assert_eq!(marker_of(&answer), marker, "{error}");
        }
    }
}

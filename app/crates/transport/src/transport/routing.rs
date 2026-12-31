use std::future::Future;
use std::time::Duration;

use http::{Request, Response, StatusCode, header};
use protocol::{HostId, PaneOrigin};
use tokio::time::error::Elapsed;

use crate::error::Error;
use crate::host::hosts::Target;
use crate::proxy::response::{
    Forwarded, NO_HOST_NAMED, error_response, marked_response, proxy_answer, readable_by,
};
use crate::transport::channel::http_conn::strip_pane_headers;
use crate::transport::local::{connect_retry_delay, forward_local};
use crate::transport::{PROXY_TIMEOUT, Transport, access_scope};

impl Transport {
    pub async fn handle(
        &self,
        origin: &PaneOrigin,
        request: Request<Vec<u8>>,
    ) -> Response<Vec<u8>> {
        let page_origin = request.headers().get(header::ORIGIN).cloned();
        let forwarded = self.route(origin, request).await;
        forwarded.unwrap_or_else(|own| readable_by(page_origin, *own))
    }

    async fn route(
        &self,
        origin: &PaneOrigin,
        mut request: Request<Vec<u8>>,
    ) -> Forwarded {
        let target_text = request.uri().path_and_query().map_or_else(
            || request.uri().path().to_owned(),
            |pq| pq.as_str().to_owned(),
        );
        if access_scope::ensure_path_allowed(origin, &target_text).is_err() {
            return proxy_answer(error_response(
                StatusCode::FORBIDDEN,
                "crowbar api is not available to this origin",
            ));
        }
        let target = match target_of(request.uri()) {
            Ok(target) => target,
            Err(e) => return proxy_answer(error_response(StatusCode::BAD_REQUEST, &e.to_string())),
        };
        strip_pane_headers(request.headers_mut());
        access_scope::stamp_extension_header(request.headers_mut(), origin);
        self.within(&target, PROXY_TIMEOUT, self.forward_to(&target, request))
            .await
            .unwrap_or_else(|_| proxy_answer(timed_out()))
    }

    async fn forward_to(
        &self,
        target: &Target,
        request: Request<Vec<u8>>,
    ) -> Forwarded {
        match target {
            Target::Local => self.forward_to_local(request).await,
            Target::Remote(id) => self.remote.forward(id, request).await,
        }
    }

    pub(crate) async fn within<T>(
        &self,
        target: &Target,
        limit: Duration,
        answer: impl Future<Output = T>,
    ) -> Result<T, Elapsed> {
        match target {
            Target::Local => tokio::time::timeout(limit, answer).await,
            Target::Remote(id) => self.remote.within(id, limit, answer).await,
        }
    }

    async fn forward_to_local(
        &self,
        request: Request<Vec<u8>>,
    ) -> Forwarded {
        let locator = match self.local.locator() {
            Ok(locator) => locator,
            Err(error) => return proxy_answer(unnamed(&error)),
        };
        forward_local(locator, request, |attempt| {
            tokio::time::sleep(connect_retry_delay(attempt))
        })
        .await
    }

    pub(crate) fn check_served(
        &self,
        host: &HostId,
    ) -> Result<(), Error> {
        match Target::of(host) {
            Target::Local => self.local.locator().map(drop),
            Target::Remote(id) => self
                .registry()
                .get(&id)
                .map(drop)
                .ok_or(Error::UnknownHost(id)),
        }
    }
}

fn unnamed(error: &Error) -> Response<Vec<u8>> {
    marked_response(StatusCode::BAD_REQUEST, NO_HOST_NAMED, &error.to_string())
}

fn timed_out() -> Response<Vec<u8>> {
    error_response(
        StatusCode::GATEWAY_TIMEOUT,
        "crowbar daemon did not answer in time",
    )
}

fn target_of(uri: &http::Uri) -> Result<Target, Error> {
    let host = uri.host().unwrap_or_default();
    let bare = uri
        .authority()
        .is_none_or(|authority| authority.as_str() == host);
    if !bare {
        return Err(Error::InvalidRequest(
            "the authority holds more than a host",
        ));
    }
    match host {
        "" | "localhost" => Ok(Target::Local),
        other => Ok(Target::of(&HostId::new(other)?)),
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::host::hosts::HostRegistry;
    use crate::proxy::response::marker_of;
    use crate::transport::remote::MemoryTokenStore;

    fn transport(socket: std::path::PathBuf) -> Transport {
        Transport::new(
            Arc::new(socket),
            Arc::new(HostRegistry::in_memory()),
            Arc::new(MemoryTokenStore::default()),
        )
    }

    fn get(uri: &str) -> Request<Vec<u8>> {
        Request::builder().uri(uri).body(Vec::new()).unwrap()
    }

    type Case = (PaneOrigin, &'static str, u16, Option<&'static str>);

    fn cases() -> [Case; 4] {
        let extension = PaneOrigin::Extension(protocol::ExtensionId::new("acme").unwrap());
        [
            (extension, "crowbar://localhost/v1/projects", 403, None),
            (
                PaneOrigin::Core,
                "crowbar://localhost/debug/pprof",
                403,
                None,
            ),
            (PaneOrigin::Core, "crowbar://Host_1/v1/x", 400, None),
            (
                PaneOrigin::Core,
                "crowbar://host-9/v1/x",
                502,
                Some(crate::proxy::response::UNKNOWN_HOST),
            ),
        ]
    }

    async fn assert_answers(subject: &Transport) {
        for (origin, uri, status, marker) in cases() {
            let answer = subject.handle(&origin, get(uri)).await;
            assert_eq!(answer.status(), status, "{uri}");
            assert_eq!(marker_of(&answer), marker, "{uri}");
        }
    }

    #[tokio::test]
    async fn a_request_that_cannot_be_routed_is_answered_without_reaching_a_daemon() {
        assert_answers(&transport(std::path::PathBuf::from(
            "/nonexistent/cb-none.sock",
        )))
        .await;
    }

    async fn assert_names_no_host(subject: &Transport) {
        for uri in ["/v1/threads", "crowbar://localhost/v1/threads"] {
            let answer = subject.handle(&PaneOrigin::Core, get(uri)).await;
            assert_eq!(answer.status(), 400, "{uri}");
            assert_eq!(marker_of(&answer), Some(NO_HOST_NAMED), "{uri}");
        }
    }

    #[tokio::test]
    async fn without_a_local_daemon_a_request_that_names_no_host_is_an_error_of_its_own() {
        let subject = Transport::remote_only(
            Arc::new(HostRegistry::in_memory()),
            Arc::new(MemoryTokenStore::default()),
        );
        assert_names_no_host(&subject).await;
    }

    #[test]
    fn an_authority_that_holds_more_than_a_host_is_refused() {
        const CASES: [&str; 3] = [
            "crowbar://user@host-1/v1/x",
            "crowbar://localhost@host-2/v1/x",
            "crowbar://host-1:99/v1/x",
        ];
        for uri in CASES {
            let uri: http::Uri = uri.parse().unwrap();
            assert!(target_of(&uri).is_err(), "{uri}");
        }
        let local: http::Uri = "crowbar://localhost/v1/x".parse().unwrap();
        assert_eq!(target_of(&local).unwrap(), Target::Local);
    }
}

use std::future::Future;
use std::sync::Arc;
use std::time::Duration;

use tauri::http;
use tauri::{AppHandle, Manager, Runtime, UriSchemeContext, UriSchemeResponder};

use crate::host::registry::is_remote_host;
use crate::host::registry::Hosts;
use crate::host::token::Store;
use crate::net::request_guard::{screen, Verdict};
use answer::{error_response, readable_by, readable_by_the_frame, sealed};
pub(crate) use answer::{HOST_IDENTITY_CHANGED, HOST_UNREACHABLE, PROXY_HEADER};

mod answer;
mod channel;
pub(crate) mod pairing;
pub(crate) mod probe;
pub(crate) mod remote;
mod unpinned;

const PROXY_TIMEOUT: Duration = Duration::from_secs(300);

fn remote_host_id(uri: &http::Uri) -> Option<&str> {
    uri.host().filter(|host| is_remote_host(host))
}

pub(crate) fn handle_request<R: Runtime>(
    ctx: &UriSchemeContext<'_, R>,
    request: http::Request<Vec<u8>>,
    responder: UriSchemeResponder,
) {
    let app = ctx.app_handle().clone();
    tauri::async_runtime::spawn(async move {
        let hosts = app.state::<Hosts>();
        let tokens = app.state::<Arc<dyn Store>>();
        let resp = answer(&hosts, &tokens, request).await;
        respond_on_main(&app, responder, resp);
    });
}

async fn answer(
    hosts: &Hosts,
    tokens: &Arc<dyn Store>,
    mut request: http::Request<Vec<u8>>,
) -> http::Response<Vec<u8>> {
    let (verdict, policy) = screen(&mut request);
    let resp = match verdict {
        Verdict::Page(origin) => readable_by(origin, timed(route(hosts, tokens, request)).await),
        Verdict::Frame => readable_by_the_frame(timed(route(hosts, tokens, request)).await),
        Verdict::Refused(origin) => readable_by(origin, refusal()),
    };
    sealed(policy, resp)
}

fn refusal() -> http::Response<Vec<u8>> {
    error_response(
        http::StatusCode::FORBIDDEN,
        "crowbar: this request is not accepted",
    )
}

async fn timed(routed: impl Future<Output = http::Response<Vec<u8>>>) -> http::Response<Vec<u8>> {
    match tokio::time::timeout(PROXY_TIMEOUT, routed).await {
        Ok(resp) => resp,
        Err(elapsed) => unanswered(&elapsed),
    }
}

fn unanswered(elapsed: &tokio::time::error::Elapsed) -> http::Response<Vec<u8>> {
    log::warn!("api proxy: the daemon did not answer: {elapsed}");
    error_response(
        http::StatusCode::GATEWAY_TIMEOUT,
        "crowbar daemon did not answer in time",
    )
}

async fn route(
    hosts: &Hosts,
    tokens: &Arc<dyn Store>,
    request: http::Request<Vec<u8>>,
) -> http::Response<Vec<u8>> {
    let Some(host_id) = remote_host_id(request.uri()).map(str::to_owned) else {
        return error_response(
            http::StatusCode::SERVICE_UNAVAILABLE,
            "no local daemon on this device",
        );
    };
    remote::forward_remote(hosts, tokens, &host_id, request).await
}

fn respond_on_main<R: Runtime>(
    app: &AppHandle<R>,
    responder: UriSchemeResponder,
    resp: http::Response<Vec<u8>>,
) {
    if let Err(error) = app.run_on_main_thread(move || responder.respond(resp)) {
        log::warn!("api proxy: could not answer on the main thread: {error}");
    }
}

#[cfg(test)]
mod tests {
    use std::io::{self, ErrorKind};

    use super::*;
    use crate::test_support::proxy_fakes::{
        header, identity, paired, registry, serve_once_tls, Keychain, HOST_ID,
    };

    fn sent(
        (method, path): (&str, &str),
        origin: Option<&str>,
        content_type: Option<&str>,
    ) -> http::Request<Vec<u8>> {
        let mut builder = http::Request::builder()
            .method(method)
            .uri(format!("crowbar://{HOST_ID}{path}"));
        if let Some(origin) = origin {
            builder = builder.header(http::header::ORIGIN, origin);
        }
        if let Some(content_type) = content_type {
            builder = builder.header(http::header::CONTENT_TYPE, content_type);
        }
        builder.body(Vec::new()).unwrap()
    }

    type Refused = (
        (&'static str, &'static str),
        Option<&'static str>,
        Option<&'static str>,
    );

    async fn assert_stopped_here(
        listener: &(dyn Fn() -> io::Result<()> + Sync),
        hosts: &Hosts,
        request: http::Request<Vec<u8>>,
    ) {
        let unreadable = Keychain::broken("the token was read");
        let shown = format!("{request:?}");

        let resp = answer(hosts, &unreadable, request).await;

        assert_eq!(resp.status(), 403, "{shown}");
        let untouched = listener().map_err(|e| e.kind());
        assert_eq!(untouched, Err(ErrorKind::WouldBlock), "{shown}");
    }

    #[ignore = "real-infra: watches a loopback listener standing in for the host"]
    async fn assert_all_stopped_here(cases: &[Refused]) {
        let listener = std::net::TcpListener::bind("127.0.0.1:0").unwrap();
        listener.set_nonblocking(true).unwrap();
        let hosts = registry(&listener.local_addr().unwrap().to_string());
        let accept = || listener.accept().map(drop);
        for (line, origin, content_type) in cases {
            assert_stopped_here(&accept, &hosts, sent(*line, *origin, *content_type)).await;
        }
    }

    #[tokio::test]
    #[ignore = "real-infra: watches a loopback listener standing in for the host"]
    async fn a_refused_request_reads_no_token_and_opens_no_connection() {
        const CASES: &[Refused] = &[
            (
                ("POST", "/v1/spaces"),
                Some("null"),
                Some("application/json"),
            ),
            (("GET", "/v1/spaces"), Some("null"), None),
            (("POST", "/v1/spaces"), None, None),
            (("POST", "/v1/spaces"), None, Some("text/plain")),
            (
                ("POST", "/v1/spaces"),
                None,
                Some("application/x-www-form-urlencoded"),
            ),
            (
                ("POST", "/v1/spaces"),
                None,
                Some("multipart/form-data; boundary=b"),
            ),
        ];
        let _serialised = crate::test_support::fd_tests().await;
        assert_all_stopped_here(CASES).await;
    }

    type Forwarded = (
        (&'static str, &'static str),
        (&'static str, Option<&'static str>),
        (Option<&'static str>, &'static str, usize),
    );

    const FROM_HOST: &[u8] = b"HTTP/1.1 200 OK\r\naccess-control-allow-origin: *\r\ncontent-length: 2\r\nconnection: close\r\n\r\nok";

    #[ignore = "real-infra: pins certificates against a loopback TLS server; the rustls verifier is the unit under test"]
    async fn assert_forwarded((line, asked, expected): &Forwarded) {
        let (upstream_origin, granted, policies) = expected;
        let (cert, key) = identity();
        let (addr, reported) = serve_once_tls(cert.clone(), key, Some(FROM_HOST.to_vec())).await;
        let hosts = registry(&addr.to_string());
        let tokens = Keychain::holding(&[(HOST_ID, &paired("sometoken", &cert))]);

        let resp = answer(&hosts, &tokens, sent(*line, Some(asked.0), asked.1)).await;

        assert_eq!(resp.status(), 200, "{line:?}");
        let head = reported.await.unwrap().expect("handshake with the host");
        assert_eq!(header(&head, "authorization"), Some("Bearer sometoken"));
        assert_eq!(header(&head, "origin"), *upstream_origin, "{line:?}");
        let allowed = resp.headers().get_all("access-control-allow-origin");
        assert_eq!(allowed.iter().collect::<Vec<_>>(), [granted], "{line:?}");
        let sealed = resp.headers().get_all("content-security-policy");
        assert_eq!(sealed.iter().count(), *policies, "{line:?}");
    }

    async fn assert_all_forwarded(cases: &[Forwarded]) {
        for case in cases {
            assert_forwarded(case).await;
        }
    }

    #[tokio::test]
    #[ignore = "real-infra: pins certificates against a loopback TLS server; the rustls verifier is the unit under test"]
    async fn a_passed_request_reaches_the_host_with_the_bearer_token() {
        const CASES: &[Forwarded] = &[
            (
                ("GET", "/v1/ext/git/ui/block.js"),
                ("null", None),
                (None, "null", 1),
            ),
            (
                ("POST", "/v1/spaces"),
                ("tauri://localhost", Some("application/json")),
                (Some("tauri://localhost"), "*", 0),
            ),
        ];
        let _serialised = crate::test_support::fd_tests().await;
        assert_all_forwarded(CASES).await;
    }

    #[test]
    fn only_a_non_localhost_authority_routes_to_a_remote_host() {
        const CASES: &[(&str, Option<&str>)] = &[
            ("crowbar://localhost/v0/projects", None),
            ("crowbar://localhost:80/v0/projects", None),
            ("crowbar://host-1/v0/projects", Some("host-1")),
        ];
        for (uri, expected) in CASES {
            let uri: http::Uri = uri.parse().unwrap();
            assert_eq!(remote_host_id(&uri), *expected, "{uri}");
        }
    }
}

#[path = "support/http_daemon.rs"]
mod http_daemon;
#[path = "support/real_infra/tls_host.rs"]
mod tls_host;

use std::sync::Arc;

use futures_util::FutureExt;
use http::{Method, Request};
use protocol::{HostId, PaneOrigin};
use transport::{
    Endpoint, Error, HostLink, HostRegistry, MemoryTokenStore, PairRequest, TokenStore, Transport,
    fingerprint_of, greet_remote_host, pair_remote_host,
};

use crate::http_daemon::{Handler, NEVER_ANSWERS, arrival, telling};
use crate::tls_host::{TlsHost, identity};

type TestResult = Result<(), Box<dyn std::error::Error>>;

const TOKEN: &str = "tok-1";

const HELLO: &str = r#"{"success":true,"data":{"min-client-revision":1,"features":[]}}"#;

fn handler() -> Handler {
    Arc::new(|seen| match (seen.method.as_str(), seen.target.as_str()) {
        ("GET", target) if target.starts_with("/v1/hello?") => (200, vec![], HELLO.into()),
        ("POST", "/v1/pair") if seen.body.windows(4).any(|w| w == b"good") => (
            200,
            vec![],
            r#"{"data":{"token":"tok-1","clientId":"c1"}}"#.into(),
        ),
        ("POST", "/v1/pair") => (403, vec![], r#"{"error":"code expired"}"#.into()),
        ("GET", "/v1/refused") => (401, vec![], "{}".into()),
        ("GET", "/v1/silent") => (NEVER_ANSWERS, vec![], String::new()),
        (_, _) if seen.header("authorization") == Some("Bearer tok-1") => {
            (200, vec![], r#"{"ok":true}"#.into())
        },
        _ => (401, vec![], "{}".into()),
    })
}

#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn host() -> Result<TlsHost, Box<dyn std::error::Error>> {
    TlsHost::start(identity()?, &[&rustls::version::TLS13], handler()).await
}

fn request<'a>(
    endpoint: &'a str,
    fingerprint: &'a str,
    code: &'a str,
) -> PairRequest<'a> {
    PairRequest {
        host_id: "host-1",
        endpoint,
        fingerprint,
        code,
        name: "test shell",
    }
}

struct Rig {
    registry: Arc<HostRegistry>,
    tokens: Arc<dyn TokenStore>,
    transport: Transport,
}

#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
fn rig() -> Rig {
    let registry = Arc::new(HostRegistry::in_memory());
    let tokens: Arc<dyn TokenStore> = Arc::new(MemoryTokenStore::default());
    let transport = Transport::new(
        Arc::new(std::path::PathBuf::from(
            "/crowbar-test-missing/remote.sock",
        )),
        Arc::clone(&registry),
        Arc::clone(&tokens),
    );
    Rig {
        registry,
        tokens,
        transport,
    }
}

#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn pair(
    rig: &Rig,
    host: &TlsHost,
    fingerprint: &str,
    code: &str,
) -> Result<String, Error> {
    let endpoint = host.endpoint();
    let request = request(&endpoint, fingerprint, code);
    let joined = pair_remote_host(&rig.registry, &rig.tokens, &request);
    Ok(joined.await?.accept())
}

fn get(path: &str) -> Request<Vec<u8>> {
    let mut built = Request::new(Vec::new());
    *built.method_mut() = Method::GET;
    *built.uri_mut() = path.parse().unwrap_or_default();
    built
}

#[tokio::test]
#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn pairing_with_the_confirmed_fingerprint_registers_the_host_and_requests_carry_the_token()
-> TestResult {
    let host = host().await?;
    let rig = rig();
    let client = pair(&rig, &host, &fingerprint_of(&host.cert_der), "good")
        .await
        .expect("paired");
    assert_eq!(client, "c1");
    let id = HostId::new("host-1").unwrap();
    assert!(rig.registry.get(&id).is_some());
    assert!(
        rig.tokens
            .load_entry("host-1")
            .unwrap()
            .is_some_and(|entry| entry.contains(TOKEN))
    );
    let answer = rig
        .transport
        .handle(&PaneOrigin::Core, get("crowbar://host-1/v1/projects"))
        .await;
    assert_eq!(answer.status(), 200);
    let sent = host.requests().pop().expect("the host saw a request");
    assert_eq!(sent.header("authorization"), Some("Bearer tok-1"));
    Ok(())
}

enum Fingerprint {
    Pinned,
    Other,
}

type Refusal = fn(&Error) -> bool;

type Case = (Fingerprint, &'static str, Refusal, usize);

const CASES: [Case; 2] = [
    (
        Fingerprint::Other,
        "good",
        |error| matches!(error, Error::IdentityChanged(_)),
        0,
    ),
    (
        Fingerprint::Pinned,
        "stale",
        |error| error.to_string().contains("code expired"),
        2,
    ),
];

#[tokio::test]
#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn a_refused_pairing_is_reported_and_leaves_no_trace() -> TestResult {
    for (fingerprint, code, reads_as, seen) in CASES {
        let host = host().await?;
        let rig = rig();
        let confirmed = match fingerprint {
            Fingerprint::Pinned => fingerprint_of(&host.cert_der),
            Fingerprint::Other => fingerprint_of(&identity()?.cert),
        };
        let error = pair(&rig, &host, &confirmed, code).await.unwrap_err();
        assert!(reads_as(&error), "{code}: {error}");
        assert_eq!(rig.registry.list().len(), 0);
        assert!(rig.tokens.load_entry("host-1").unwrap().is_none());
        assert_eq!(
            host.requests().len(),
            seen,
            "{code}: requests that reached the host"
        );
    }
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn a_host_that_changes_its_certificate_after_pairing_never_sees_the_token() -> TestResult {
    let host = host().await?;
    let rig = rig();
    pair(&rig, &host, &fingerprint_of(&host.cert_der), "good")
        .await
        .expect("paired");
    let impostor = TlsHost::start(identity()?, &[&rustls::version::TLS13], handler()).await?;
    let id = HostId::new("host-1").unwrap();
    rig.registry
        .insert(id, Endpoint::parse(&impostor.endpoint()).unwrap())
        .await
        .unwrap();
    let answer = rig
        .transport
        .handle(&PaneOrigin::Core, get("crowbar://host-1/v1/projects"))
        .await;
    assert_eq!(transport::marker_of(&answer), Some("host-identity-changed"));
    assert_eq!(
        impostor.requests().len(),
        0,
        "the bearer token never reached the impostor"
    );
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn a_host_that_only_speaks_tls12_is_not_dialled_with_the_token() -> TestResult {
    let old = TlsHost::start(identity()?, &[&rustls::version::TLS12], handler()).await?;
    let rig = rig();
    let error = pair(&rig, &old, &fingerprint_of(&old.cert_der), "good")
        .await
        .unwrap_err();
    assert!(!matches!(error, Error::Refused { .. }), "{error}");
    assert_eq!(old.requests().len(), 0);
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn an_unreachable_host_is_marked_unreachable() -> TestResult {
    let host = host().await?;
    let rig = rig();
    pair(&rig, &host, &fingerprint_of(&host.cert_der), "good")
        .await
        .expect("paired");
    let port_hold = tokio::net::TcpSocket::new_v4().unwrap();
    port_hold.bind(([127, 0, 0, 1], 0).into()).unwrap();
    let endpoint = Endpoint::parse(&port_hold.local_addr().unwrap().to_string()).unwrap();
    rig.registry
        .insert(HostId::new("host-1").unwrap(), endpoint)
        .await
        .unwrap();
    let answer = rig
        .transport
        .handle(&PaneOrigin::Core, get("crowbar://host-1/v1/projects"))
        .await;
    assert_eq!(transport::marker_of(&answer), Some("host-unreachable"));
    Ok(())
}

#[derive(Debug)]
struct FullKeychain {
    complaint: &'static str,
}

impl TokenStore for FullKeychain {
    fn load_entry(
        &self,
        _host_id: &str,
    ) -> Result<Option<String>, Error> {
        Ok(None)
    }

    fn set(
        &self,
        _host_id: &str,
        _entry: &str,
    ) -> Result<(), Error> {
        Err(Error::Store(self.complaint.into()))
    }

    fn delete(
        &self,
        _host_id: &str,
    ) -> Result<(), Error> {
        Ok(())
    }
}

#[tokio::test]
#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn a_token_the_keychain_cannot_keep_is_revoked_on_the_host() -> TestResult {
    let host = host().await?;
    let registry = Arc::new(HostRegistry::in_memory());
    let tokens: Arc<dyn TokenStore> = Arc::new(FullKeychain {
        complaint: "the keychain is full",
    });
    let endpoint = host.endpoint();
    let fingerprint = fingerprint_of(&host.cert_der);
    let pairing = request(&endpoint, &fingerprint, "good");
    let error = pair_remote_host(&registry, &tokens, &pairing)
        .await
        .unwrap_err();
    assert!(matches!(error, Error::NotRecorded { .. }), "{error}");
    assert_eq!(registry.list().len(), 0);
    let revoke = host
        .requests()
        .into_iter()
        .find(|seen| seen.method == "DELETE")
        .expect("revoked on the host");
    assert_eq!(revoke.target, "/v1/clients/c1");
    assert_eq!(revoke.header("authorization"), Some("Bearer tok-1"));
    Ok(())
}

const OLDER_ANSWERS: [(u16, &str); 4] = [
    (200, "<!doctype html><html></html>"),
    (200, ""),
    (404, "404 page not found"),
    (
        426,
        r#"{"success":false,"error":"Update Crowbar on this host"}"#,
    ),
];

fn older(
    status: u16,
    body: &'static str,
) -> Handler {
    Arc::new(move |_| (status, vec![], body.into()))
}

#[tokio::test]
#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn an_older_host_is_asked_for_an_update_and_never_sent_the_code() -> TestResult {
    for (status, body) in OLDER_ANSWERS {
        let host =
            TlsHost::start(identity()?, &[&rustls::version::TLS13], older(status, body)).await?;
        let rig = rig();
        let error = pair(&rig, &host, &fingerprint_of(&host.cert_der), "good")
            .await
            .expect_err("an older host");
        assert_eq!(error.to_string(), "Update Crowbar on this host", "{status}");
        let early = greet_remote_host(&host.endpoint(), &fingerprint_of(&host.cert_der))
            .await
            .expect_err("an older host");
        assert!(matches!(early, Error::HostOutdated), "{early}");
        let targets: Vec<String> = host
            .requests()
            .into_iter()
            .map(|seen| seen.target)
            .collect();
        assert_eq!(targets.len(), 2, "one greeting each: {targets:?}");
        assert!(
            targets
                .iter()
                .all(|target| target.starts_with("/v1/hello?")),
            "{targets:?}"
        );
        assert!(rig.registry.get(&HostId::new("host-1")?).is_none());
        assert_eq!(rig.tokens.load_entry("host-1")?, None);
    }
    Ok(())
}

async fn ask(
    rig: &Rig,
    path: &str,
) -> http::Response<Vec<u8>> {
    let uri = format!("crowbar://host-1{path}");
    rig.transport.handle(&PaneOrigin::Core, get(&uri)).await
}

#[tokio::test]
#[ignore = "real-infra: pairs and dials a fake host over a loopback TLS socket"]
async fn a_follower_hears_how_the_connection_to_a_host_is() -> TestResult {
    let (tell, mut arrived) = tokio::sync::mpsc::unbounded_channel();
    let versions = [&rustls::version::TLS13];
    let host = TlsHost::start(identity()?, &versions, telling(tell, handler())).await?;
    let impostor = TlsHost::start(identity()?, &versions, handler()).await?;
    let rig = rig();
    pair(&rig, &host, &fingerprint_of(&host.cert_der), "good").await?;
    let mut events = rig.transport.host_events();

    ask(&rig, "/v1/projects").await;
    assert_eq!(events.recv().await?.link, HostLink::Connected);
    ask(&rig, "/v1/refused").await;
    assert_eq!(events.recv().await?.link, HostLink::KeyRefused);
    ask(&rig, "/v1/projects").await;
    assert_eq!(events.recv().await?.link, HostLink::Connected);
    let hang_up = arrival(&mut arrived, "/v1/silent").map(|()| host.close_connections());
    let (cut_off, ()) = tokio::join!(ask(&rig, "/v1/silent"), hang_up);
    assert_eq!(cut_off.status(), 502);
    assert_eq!(events.recv().await?.link, HostLink::Unreachable);
    let elsewhere = Endpoint::parse(&impostor.endpoint())?;
    rig.registry
        .insert(HostId::new("host-1")?, elsewhere)
        .await?;
    ask(&rig, "/v1/projects").await;
    let last = events.recv().await?;
    assert_eq!(last.link, HostLink::IdentityChanged);
    assert_eq!(rig.transport.host_link(&last.host), Some(last.link));
    Ok(())
}

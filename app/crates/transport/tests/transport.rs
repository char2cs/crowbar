#[path = "support/real_infra/daemon.rs"]
mod daemon;
#[path = "support/http_daemon.rs"]
mod http_daemon;
#[path = "support/real_infra/long_chat.rs"]
mod long_chat;
#[path = "support/real_infra/phone.rs"]
mod phone;
#[path = "support/real_infra/street.rs"]
mod street;
#[path = "support/real_infra/tls_host.rs"]
mod tls_host;

use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Mutex};

use futures_util::{SinkExt, StreamExt};
use http::{Method, Request};
use protocol::{ExtensionId, HostId, PaneOrigin};
use tokio::sync::mpsc::UnboundedReceiver;
use tokio_tungstenite::tungstenite::Message;
use transport::{
    EXTENSION_HEADER, Error, HostRegistry, KEY_REFUSED, MemoryTokenStore, NO_HOST_NAMED,
    PairRequest, PairingLink, Sighting, Transport, fingerprint_of, pair_remote_host,
    recognized_host,
};

use crate::daemon::Daemon;
use crate::http_daemon::{Handler, Log, NEVER_ANSWERS, UPGRADES, arrival, serve_http, telling};
use crate::long_chat::LongChat;
use crate::phone::{Page, Phone};
use crate::street::{Address, Street};

type Failure = Box<dyn std::error::Error>;
type TestResult = Result<(), Failure>;

#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
fn socket() -> std::io::Result<(tempfile::TempDir, std::path::PathBuf)> {
    let dir = tempfile::tempdir()?;
    let path = dir.path().join("daemon.sock");
    Ok((dir, path))
}

fn transport_at(path: std::path::PathBuf) -> Transport {
    Transport::new(
        Arc::new(path),
        Arc::new(HostRegistry::in_memory()),
        Arc::new(MemoryTokenStore::default()),
    )
}

#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
fn daemon(
    path: &std::path::Path,
    handler: Handler,
) -> std::io::Result<Log> {
    let listener = tokio::net::UnixListener::bind(path)?;
    let log: Log = Arc::new(Mutex::new(Vec::new()));
    let seen = Arc::clone(&log);
    tokio::spawn(accept_loop(listener, handler, seen));
    Ok(log)
}

#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
async fn accept_loop(
    listener: tokio::net::UnixListener,
    handler: Handler,
    seen: Log,
) {
    while let Ok((stream, _)) = listener.accept().await {
        tokio::spawn(serve_http(stream, Arc::clone(&handler), Arc::clone(&seen)));
    }
}

fn request(
    method: Method,
    uri: &str,
    body: &[u8],
) -> Request<Vec<u8>> {
    let mut built = Request::new(body.to_vec());
    *built.method_mut() = method;
    *built.uri_mut() = uri.parse().unwrap_or_default();
    built
}

fn ok(body: &str) -> Handler {
    let body = body.to_owned();
    Arc::new(move |_| {
        (
            200,
            vec![("content-type".into(), "application/json".into())],
            body.clone(),
        )
    })
}

#[tokio::test]
#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
async fn a_request_reaches_the_daemon_with_its_method_body_and_headers_and_the_answer_returns()
-> TestResult {
    let (_dir, path) = socket()?;
    let log = daemon(
        &path,
        Arc::new(|seen| {
            (
                201,
                vec![("x-seen".into(), seen.target.clone())],
                format!("got {}", seen.body.len()),
            )
        }),
    )?;
    let transport = transport_at(path);
    let mut req = request(
        Method::POST,
        "crowbar://localhost/v1/threads?limit=5",
        b"hello",
    );
    req.headers_mut().insert("x-pane", "p1".parse().unwrap());
    let answer = transport.handle(&PaneOrigin::Core, req).await;
    assert_eq!(answer.status(), 201);
    assert_eq!(answer.body(), b"got 5");
    assert_eq!(answer.headers()["x-seen"], "/v1/threads?limit=5");
    let seen = log.lock().unwrap()[0].clone();
    assert_eq!(
        (seen.method.as_str(), seen.body.as_slice()),
        ("POST", &b"hello"[..])
    );
    assert_eq!(seen.header("x-pane"), Some("p1"));
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
async fn the_extension_header_is_stamped_for_extensions_and_stripped_from_core_requests()
-> TestResult {
    let (_dir, path) = socket()?;
    let log = daemon(&path, ok("{}"))?;
    let transport = transport_at(path);
    let acme = PaneOrigin::Extension(ExtensionId::new("acme").unwrap());
    transport
        .handle(
            &acme,
            request(Method::GET, "crowbar://localhost/v1/ext/acme/x", b""),
        )
        .await;
    let mut forged = request(Method::GET, "crowbar://localhost/v1/projects", b"");
    forged
        .headers_mut()
        .insert(EXTENSION_HEADER, "victim".parse().unwrap());
    transport.handle(&PaneOrigin::Core, forged).await;
    let seen = log.lock().unwrap().clone();
    assert_eq!(seen[0].header(EXTENSION_HEADER), Some("acme"));
    assert_eq!(
        seen[1].header(EXTENSION_HEADER),
        None,
        "a pane cannot name an extension"
    );
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
async fn an_extension_cannot_reach_core_routes_and_the_daemon_never_hears_of_it() -> TestResult {
    let (_dir, path) = socket()?;
    let log = daemon(&path, ok("{}"))?;
    let transport = transport_at(path);
    let acme = PaneOrigin::Extension(ExtensionId::new("acme").unwrap());
    let cases = [
        "crowbar://localhost/v1/projects",
        "crowbar://localhost/v1/ext/other/x",
        "crowbar://localhost/v1/ext/acme/../projects",
        "crowbar://localhost/v1/ext/acme/%2e%2e/projects",
        "crowbar://localhost/v1/ext/acme//x",
        "crowbar://localhost/debug/pprof",
    ];
    for uri in cases {
        let answer = transport
            .handle(&acme, request(Method::GET, uri, b""))
            .await;
        assert_eq!(answer.status(), 403, "{uri}");
    }
    assert_eq!(log.lock().unwrap().len(), 0);
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
async fn a_daemon_supplied_proxy_marker_is_not_passed_to_the_page() -> TestResult {
    let (_dir, path) = socket()?;
    daemon(
        &path,
        Arc::new(|_| {
            (
                200,
                vec![("x-crowbar-proxy".into(), "host-identity-changed".into())],
                "{}".into(),
            )
        }),
    )?;
    let transport = transport_at(path);
    let answer = transport
        .handle(
            &PaneOrigin::Core,
            request(Method::GET, "crowbar://localhost/v1/x", b""),
        )
        .await;
    assert_eq!(transport::marker_of(&answer), None);
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
async fn cors_is_granted_only_to_answers_the_proxy_wrote() -> TestResult {
    let (_dir, path) = socket()?;
    daemon(&path, ok("{}"))?;
    let transport = transport_at(path.clone());
    let mut served = request(Method::GET, "crowbar://localhost/v1/x", b"");
    served
        .headers_mut()
        .insert("origin", "crowbar://app".parse().unwrap());
    let answer = transport.handle(&PaneOrigin::Core, served).await;
    assert!(
        answer
            .headers()
            .get("access-control-allow-origin")
            .is_none(),
        "the daemon grants its own"
    );

    std::fs::remove_file(&path).unwrap();
    let mut refused = request(Method::POST, "crowbar://localhost/v1/x", b"");
    refused
        .headers_mut()
        .insert("origin", "crowbar://app".parse().unwrap());
    let answer = transport.handle(&PaneOrigin::Core, refused).await;
    assert_eq!(answer.status(), 503);
    assert_eq!(transport::marker_of(&answer), Some("daemon-unavailable"));
    assert_eq!(
        answer.headers()["access-control-allow-origin"],
        "crowbar://app"
    );
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
async fn a_large_body_goes_through_intact_in_both_directions() -> TestResult {
    let (_dir, path) = socket()?;
    daemon(
        &path,
        Arc::new(|seen| {
            (
                200,
                vec![],
                String::from_utf8_lossy(&seen.body).into_owned(),
            )
        }),
    )?;
    let transport = transport_at(path);
    let payload = "x".repeat(4 * 1024 * 1024);
    let answer = transport
        .handle(
            &PaneOrigin::Core,
            request(Method::POST, "crowbar://localhost/v1/x", payload.as_bytes()),
        )
        .await;
    assert_eq!(answer.body().len(), payload.len());
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: end to end against a fake daemon on a real unix socket"]
async fn an_unregistered_remote_host_is_a_bad_gateway() -> TestResult {
    let (_dir, path) = socket()?;
    let transport = transport_at(path);
    let answer = transport
        .handle(
            &PaneOrigin::Core,
            request(Method::GET, "crowbar://host-7/v1/x", b""),
        )
        .await;
    assert_eq!(answer.status(), 502);
    Ok(())
}

const HELLO: &str = r#"{"success":true,"data":{"min-client-revision":1,"features":[]}}"#;
const THREADS: &str = r#"{"data":[{"title":"Fix the build"}]}"#;
const STREAM: &str = "/v1/threads/t1/stream";

fn redeemed(body: &[u8]) -> (u16, &'static str) {
    match String::from_utf8_lossy(body) {
        text if text.contains("482913") => (
            200,
            r#"{"data":{"token":"tok-1","clientId":"c1","name":"Studio Mac"}}"#,
        ),
        text if text.contains("000401") => (401, r#"{"error":"pairing code is not valid"}"#),
        _ => (403, r#"{"error":"not now"}"#),
    }
}

fn computer() -> Handler {
    let silent_once = AtomicBool::new(true);
    Arc::new(move |seen| {
        let paired = seen.header("authorization") == Some("Bearer tok-1");
        let first = || silent_once.swap(false, Ordering::SeqCst);
        let (status, body) = match (seen.method.as_str(), seen.target.as_str()) {
            ("GET", "/v1/hello?unanswered") => (NEVER_ANSWERS, ""),
            ("GET", target) if target.starts_with("/v1/hello?") => (200, HELLO),
            ("POST", "/v1/pair") => redeemed(&seen.body),
            ("DELETE", _) => (200, "{}"),
            _ if !paired => (401, "{}"),
            ("GET", STREAM) => (UPGRADES, ""),
            ("GET", "/v1/silent") => (NEVER_ANSWERS, ""),
            (_, "/v1/slow") if first() => (NEVER_ANSWERS, ""),
            _ => (200, THREADS),
        };
        (status, vec![], body.to_owned())
    })
}

const REACHABLE: [&[Address]; 3] = [
    &[Address::Right],
    &[Address::Nobody, Address::Right],
    &[Address::AnotherComputer, Address::Right],
];

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_link_pairs_with_the_right_computer_wherever_it_answers() -> TestResult {
    for addresses in REACHABLE {
        let street = Street::open(computer()).await?;
        let phone = Phone::start()?;
        assert_eq!(phone.pair(&street.link(addresses, "482913")?).await?, "c1");
        let known = phone.registry.known(&HostId::new("host-1")?);
        let known = known.ok_or("the host is not known")?;
        assert_eq!(known.endpoint().to_string(), street.right.endpoint());
        assert_eq!(known.others().len(), addresses.len() - 1);
        assert_eq!(known.name(), Some("Studio Mac"));
        assert_eq!(phone.ask("GET", "/v1/threads").await?.status(), 200);
        assert_eq!(street.another.requests().len(), 0, "it never saw the code");
    }
    Ok(())
}

#[ignore = "real-infra: writes a hosts file to a temporary folder"]
fn hosts_file(
    addresses: [String; 2]
) -> Result<tempfile::NamedTempFile, Box<dyn std::error::Error>> {
    let [first, other] = addresses;
    let hosts = serde_json::json!({ "version": 1, "hosts": [{
        "id": "host-1",
        "endpoint": first,
        "otherAddresses": [other],
        "name": "Studio Mac",
    }] });
    let file = tempfile::NamedTempFile::new()?;
    std::fs::write(file.path(), hosts.to_string())?;
    Ok(file)
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets and a hosts file"]
async fn the_right_computer_answers_wherever_it_is_and_another_never_sees_the_key() -> TestResult {
    for elsewhere in [Address::Nobody, Address::AnotherComputer] {
        let street = Street::open(computer()).await?;
        let before = Phone::start()?;
        before
            .pair(&street.link(&[Address::Right], "482913")?)
            .await?;
        let file = hosts_file([street.endpoint(elsewhere), street.right.endpoint()])?;
        let phone = Phone::knowing(HostRegistry::open(file.path())?, before.tokens)?;
        assert_eq!(phone.ask("GET", "/v1/threads").await?.status(), 200);
        assert_eq!(street.another.requests().len(), 0, "it never saw the key");
    }
    Ok(())
}

#[ignore = "real-infra: a socket whose queue is full, so it drops callers silently"]
async fn full_queue() -> std::io::Result<(tokio::net::TcpListener, tokio::net::TcpStream)> {
    use tokio::net::{TcpSocket, TcpStream};
    let socket = TcpSocket::new_v4()?;
    socket.bind(([127, 0, 0, 1], 0).into())?;
    let listener = socket.listen(0)?;
    let waiting = TcpStream::connect(listener.local_addr()?).await?;
    Ok((listener, waiting))
}

#[tokio::test]
#[ignore = "real-infra: a silent socket on loopback and a hosts file"]
async fn an_address_that_drops_callers_silently_is_unreachable_once_the_limit_has_passed()
-> TestResult {
    let street = Street::open(computer()).await?;
    let before = Phone::start()?;
    let link = street.link(&[Address::Right], "482913")?;
    before.pair(&link).await?;
    let (silent, _waiting) = full_queue().await?;
    let silent = silent.local_addr()?.to_string();
    let file = hosts_file([silent.clone(), silent])?;
    let phone = Phone::knowing(HostRegistry::open(file.path())?, before.tokens)?;
    tokio::time::pause();
    assert_eq!(phone.ask("GET", "/v1/threads").await?.status(), 503);
    Ok(())
}

const REQUESTS_WHILE_SLOW: usize = 5;

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets and a hosts file"]
async fn a_first_address_that_is_only_slower_stays_first() -> TestResult {
    let street = Street::open(computer()).await?;
    let before = Phone::start()?;
    before
        .pair(&street.link(&[Address::Right], "482913")?)
        .await?;
    let slow = tokio::net::TcpListener::bind(("127.0.0.1", 0)).await?;
    let file = hosts_file([slow.local_addr()?.to_string(), street.right.endpoint()])?;
    let written = std::fs::read(file.path())?;
    let phone = Phone::knowing(HostRegistry::open(file.path())?, before.tokens)?;
    for _ in 0..REQUESTS_WHILE_SLOW {
        assert_eq!(phone.ask("GET", "/v1/threads").await?.status(), 200);
    }
    assert_eq!(std::fs::read(file.path())?, written);
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets and a hosts file"]
async fn a_host_that_lost_its_key_is_paired_again_under_its_name() -> TestResult {
    let street = Street::open(computer()).await?;
    let nobody = street.endpoint(Address::Nobody);
    let file = hosts_file([nobody.clone(), nobody])?;
    let named = std::fs::read_to_string(file.path())?.replace("Studio Mac", "My Mac");
    let marked = named.replace("\"id\":", "\"colour\":\"red\",\"id\":");
    std::fs::write(file.path(), marked)?;
    let registry = HostRegistry::open(file.path())?;
    let phone = Phone::knowing(registry, Arc::new(MemoryTokenStore::default()))?;
    let link = street.link(&[Address::Right], "482913")?;
    phone.pair(&link).await?;
    let known = phone.registry.known(&HostId::new("host-1")?);
    let known = known.ok_or("the host is not known")?;
    assert_eq!(known.name(), Some("My Mac"));
    let kept: serde_json::Value = serde_json::from_slice(&std::fs::read(file.path())?)?;
    assert_eq!(kept["hosts"][0]["colour"], "red");
    assert_eq!(known.endpoint().to_string(), street.right.endpoint());
    let shown = link.fingerprint();
    let seen = Sighting {
        fingerprint: &shown,
        addresses: link.addresses(),
        awaited: None,
    };
    let found = recognized_host(&phone.transport, &seen);
    assert_eq!(found.await?, Some(HostId::new("host-1")?));
    Ok(())
}

const ANOTHER_PIN: &str = "0000000000000000000000000000000000000000000000000000000000000000";

type Before = (Option<&'static str>, Option<&'static str>);

const PAIRED_BEFORE: [Before; 2] = [(None, Some("Bearer tok-1")), (Some(ANOTHER_PIN), None)];

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn the_key_it_holds_is_shown_only_to_the_computer_it_belongs_to() -> TestResult {
    for (pin, shown) in PAIRED_BEFORE {
        let street = Street::open(computer()).await?;
        let phone = Phone::start()?;
        let link = street.link(&[Address::Right], "482913")?;
        phone.pair(&link).await?;
        let entry = pin.map(|pin| serde_json::json!({ "token": "tok-1", "pin": pin }).to_string());
        entry.map_or(Ok(()), |entry| phone.tokens.set("host-1", &entry))?;
        phone.pair(&link).await?;
        let sent = street.right.requests().pop().ok_or("nothing was asked")?;
        assert_eq!(sent.target, "/v1/pair");
        assert_eq!(sent.header("authorization"), shown);
    }
    Ok(())
}

const LEFT: std::time::Duration = std::time::Duration::from_secs(5);
const OLD_KEY: &str = "tok-0";

#[derive(Clone, Copy, Debug)]
enum Leaving {
    WhileItAsks,
    BeforeItHears,
}

type Left = (Leaving, Option<&'static str>, &'static str);

const LEFT_BEHIND: [Left; 3] = [
    (Leaving::WhileItAsks, None, "Bearer tok-1"),
    (Leaving::WhileItAsks, Some(OLD_KEY), "Bearer tok-0"),
    (Leaving::BeforeItHears, None, "Bearer tok-1"),
];

async fn leave(
    leaving: Leaving,
    (phone, link): (&Phone, &PairingLink),
    arrived: &mut UnboundedReceiver<String>,
) -> Result<(), Error> {
    match leaving {
        Leaving::WhileItAsks => tokio::select! {
            biased;
            () = arrival(arrived, "/v1/pair") => Ok(()),
            joined = phone.join(link) => joined.map(drop),
        },
        Leaving::BeforeItHears => phone.join(link).await.map(drop),
    }
}

#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn left_behind((leaving, held, revoked_with): Left) -> TestResult {
    let (tell, mut arrived) = tokio::sync::mpsc::unbounded_channel();
    let street = Street::open(telling(tell, computer())).await?;
    let phone = Phone::start()?;
    let link = street.link(&[Address::Right], "482913")?;
    let text = street.link_text(&[Address::Right], "482913");
    let pin = text.split(['&', '=']).nth(5).ok_or("no key")?;
    let entry = held.map(|key| serde_json::json!({ "token": key, "pin": pin }).to_string());
    let mut entry = entry.iter();
    entry.try_for_each(|entry| phone.tokens.set("host-1", entry))?;
    leave(leaving, (&phone, &link), &mut arrived).await?;
    let revoked = arrival(&mut arrived, "/v1/clients/c1");
    tokio::time::timeout(LEFT, revoked).await?;
    let sent = street.right.requests().pop().ok_or("nothing was asked")?;
    let key = sent.header("authorization");
    assert_eq!(key, Some(revoked_with), "{leaving:?}");
    assert!(phone.registry.list().is_empty(), "{leaving:?} {held:?}");
    let kept = phone.tokens.load_entry("host-1")?;
    let kept = kept.is_some_and(|kept| kept.contains(OLD_KEY));
    assert_eq!(kept, held.is_some(), "{leaving:?}: the key from before");
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_pairing_that_is_left_after_the_code_was_sent_is_undone() -> TestResult {
    for left in LEFT_BEHIND {
        left_behind(left).await?;
    }
    Ok(())
}

type Typed = (&'static str, fn(&Result<String, Error>) -> bool);

const TYPED: [Typed; 3] = [
    ("482913", |answer| {
        answer.as_ref().is_ok_and(|client| client == "c1")
    }),
    ("000401", |answer| matches!(answer, Err(Error::CodeRefused))),
    ("000403", |answer| {
        matches!(answer, Err(Error::Refused { status: 403, .. }))
    }),
];

#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn typed(code: &str) -> Result<(Result<String, Error>, Option<String>), Failure> {
    let street = Street::open(computer()).await?;
    let phone = Phone::start()?;
    let request = PairRequest {
        host_id: "host-1",
        endpoint: &street.right.endpoint(),
        fingerprint: &fingerprint_of(&street.right.cert_der),
        code,
        name: "test phone",
    };
    let joined = pair_remote_host(&phone.registry, &phone.tokens, &request).await;
    let answer = joined.map(transport::Joined::accept);
    let known = phone.registry.known(&HostId::new("host-1")?);
    let name = known.as_ref().and_then(transport::KnownHost::name);
    Ok((answer, name.map(str::to_owned)))
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_typed_code_pairs_or_says_why_as_a_link_does() -> TestResult {
    for (code, reads_as) in TYPED {
        let (answer, name) = typed(code).await?;
        assert!(reads_as(&answer), "{code}: {answer:?}");
        let wanted = answer.is_ok().then_some("Studio Mac");
        assert_eq!(name.as_deref(), wanted, "{code}");
    }
    Ok(())
}

type Refusal = fn(&Error) -> bool;

type Unpaired = (&'static [Address], &'static str, Refusal);

const UNPAIRED: [Unpaired; 4] = [
    (&[Address::Nobody, Address::Nobody], "482913", |error| {
        matches!(error, Error::HostUnreachable(_))
    }),
    (
        &[Address::AnotherComputer, Address::Nobody],
        "482913",
        |error| matches!(error, Error::IdentityChanged(_)),
    ),
    (&[Address::Right], "000401", |error| {
        matches!(error, Error::CodeRefused)
    }),
    (&[Address::Right], "000403", |error| {
        matches!(error, Error::Refused { status: 403, .. })
    }),
];

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_link_that_does_not_pair_says_why_and_leaves_no_trace() -> TestResult {
    for (addresses, code, reads_as) in UNPAIRED {
        let street = Street::open(computer()).await?;
        let phone = Phone::start()?;
        let error = phone.pair(&street.link(addresses, code)?).await;
        let error = error.err().ok_or("it paired")?;
        assert!(reads_as(&error), "{code}: {error}");
        assert_eq!(phone.registry.list().len(), 0);
        assert_eq!(phone.tokens.load_entry("host-1")?, None);
        assert_eq!(street.another.requests().len(), 0, "it never saw the code");
    }
    Ok(())
}

async fn echoes(page: &mut Page) -> bool {
    let probe = Message::Text("probe".into());
    page.send(probe.clone()).await.is_ok()
        && matches!(page.next().await, Some(Ok(heard)) if heard == probe)
}

async fn ends(page: &mut Page) {
    while let Some(Ok(_)) = page.next().await {}
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_phone_pairs_lists_loses_the_connection_and_goes_on_after_it_comes_back() -> TestResult {
    let street = Street::open(computer()).await?;
    let phone = Phone::start()?;
    let link = street.link(&[Address::Nobody, Address::Right], "482913")?;
    phone.pair(&link).await?;

    let listed = phone.ask("GET", "/v1/threads").await?;
    assert_eq!(listed.body(), THREADS.as_bytes());
    let unnamed = phone.ask_host("local", "GET", "/v1/threads").await?;
    assert_eq!(unnamed.proxy_marker(), Some(NO_HOST_NAMED));

    let mut page = phone.open_page(STREAM).await?;
    assert!(echoes(&mut page).await);
    street.right.close_connections();
    ends(&mut page).await;

    let port = phone.relay.addr().port();
    assert_eq!(phone.relay.reopen().await?.port(), port);
    phone.transport.resume().await;
    let listed = phone.ask("GET", "/v1/threads").await?;
    assert_eq!(listed.body(), THREADS.as_bytes());
    assert!(echoes(&mut phone.open_page(STREAM).await?).await);
    Ok(())
}
fn revoking(
    computer: Handler,
    revoked: Arc<AtomicBool>,
) -> Handler {
    Arc::new(move |seen| {
        let is_open = seen.target.starts_with("/v1/hello?");
        let is_refused = !is_open && revoked.load(Ordering::SeqCst);
        let refused = is_refused.then(|| (401, vec![], "{}".to_owned()));
        refused.unwrap_or_else(|| computer(seen))
    })
}

#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn farewell(page: &mut Page) -> Option<String> {
    let message = page.next().await?.ok()?;
    let Message::Close(Some(frame)) = message else {
        return None;
    };
    Some(frame.reason.to_string())
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_computer_that_took_the_key_away_says_so_to_who_opens_a_stream() -> TestResult {
    let revoked = Arc::new(AtomicBool::new(false));
    let street = Street::open(revoking(computer(), Arc::clone(&revoked))).await?;
    let phone = Phone::start()?;
    phone
        .pair(&street.link(&[Address::Right], "482913")?)
        .await?;
    let mut page = phone.open_page(STREAM).await?;
    assert!(echoes(&mut page).await);
    revoked.store(true, Ordering::SeqCst);
    street.right.close_connections();
    ends(&mut page).await;
    let hello = phone.ask("GET", "/v1/hello?client-revision=1").await?;
    assert_eq!(hello.status(), 200, "the hello needs no key");
    let told = farewell(&mut phone.open_page(STREAM).await?).await;
    assert_eq!(told.as_deref(), Some(KEY_REFUSED));
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn the_old_connections_end_before_the_computers_answer_the_call() -> TestResult {
    let street = Street::open(computer()).await?;
    let phone = Phone::start()?;
    phone
        .pair(&street.link(&[Address::Right], "482913")?)
        .await?;
    let mut page = phone.open_page(STREAM).await?;
    assert!(echoes(&mut page).await, "the stream is open");
    let called = phone.transport.resume();
    ends(&mut page).await;
    called.await;
    Ok(())
}

async fn come_back_after(
    phone: &Phone,
    arrived: &mut UnboundedReceiver<String>,
) {
    arrival(arrived, "/v1/slow").await;
    phone.transport.resume().await;
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn what_waits_on_an_old_connection_ends_when_the_phone_comes_back() -> TestResult {
    let cases = [("GET", 200, None, 2), ("POST", 503, Some("answer-lost"), 1)];
    for (method, status, marker, times) in cases {
        let (tell, mut arrived) = tokio::sync::mpsc::unbounded_channel();
        let street = Street::open(telling(tell, computer())).await?;
        let phone = Phone::start()?;
        phone
            .pair(&street.link(&[Address::Right], "482913")?)
            .await?;
        let mut page = phone.open_page(STREAM).await?;
        assert!(echoes(&mut page).await, "{method}");
        let answer = tokio::join!(
            phone.ask(method, "/v1/slow"),
            come_back_after(&phone, &mut arrived),
        );
        let answer = answer.0?;
        assert_eq!(
            (answer.status(), answer.proxy_marker()),
            (status, marker),
            "{method}"
        );
        ends(&mut page).await;
        let sent = street.right.requests();
        let sent = sent.iter().filter(|seen| seen.target == "/v1/slow").count();
        assert_eq!(sent, times, "{method}");
    }
    Ok(())
}

type Release = std::sync::mpsc::Receiver<()>;

fn wait_for_release(
    asked: &str,
    released: &Mutex<Release>,
) {
    if asked != "/v1/threads" {
        return;
    }
    let released = released.lock();
    tokio::task::block_in_place(|| released.map(|held| held.recv().ok()).ok());
}

fn holding(
    released: Release,
    handler: Handler,
) -> Handler {
    let released = Mutex::new(released);
    Arc::new(move |seen| {
        wait_for_release(&seen.target, &released);
        handler(seen)
    })
}

#[tokio::test(flavor = "multi_thread")]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_removed_computer_stays_removed_when_an_answer_comes_after_all() -> TestResult {
    let (tell, mut arrived) = tokio::sync::mpsc::unbounded_channel();
    let (release, released) = std::sync::mpsc::channel::<()>();
    let street = Street::open(telling(tell, holding(released, computer()))).await?;
    let phone = Phone::start()?;
    phone
        .pair(&street.link(&[Address::Right], "482913")?)
        .await?;
    let host = HostId::new("host-1")?;
    let removal = async {
        arrival(&mut arrived, "/v1/threads").await;
        let removed = phone.transport.remove_host(&host).await;
        release.send(()).ok();
        removed
    };
    let (answer, removed) = tokio::join!(phone.ask("GET", "/v1/threads"), removal);
    removed?;
    assert_eq!(answer?.status(), 200);
    assert_eq!(phone.ask("GET", "/v1/threads").await?.status(), 502);
    Ok(())
}

async fn pass_the_limit(arrived: &mut UnboundedReceiver<String>) {
    arrival(arrived, "/v1/silent").await;
    tokio::time::pause();
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_computer_that_leaves_a_hello_unanswered_is_unreachable_without_a_long_wait() -> TestResult
{
    const HELLO_TO_THE_SILENT: &str = "/v1/hello?unanswered";
    let (tell, mut arrived) = tokio::sync::mpsc::unbounded_channel();
    let street = Street::open(telling(tell, computer())).await?;
    let phone = Phone::start()?;
    phone
        .pair(&street.link(&[Address::Right], "482913")?)
        .await?;
    let began = tokio::time::Instant::now();
    let limit_passes = async {
        arrival(&mut arrived, HELLO_TO_THE_SILENT).await;
        tokio::time::pause();
    };
    let (answer, ()) = tokio::join!(phone.ask("GET", HELLO_TO_THE_SILENT), limit_passes);
    assert_eq!(answer?.status(), 503);
    assert!(began.elapsed() < 2 * LEFT);
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: fake computers on loopback TLS sockets"]
async fn a_computer_that_never_answers_is_unreachable_once_the_limit_has_passed() -> TestResult {
    let (tell, mut arrived) = tokio::sync::mpsc::unbounded_channel();
    let street = Street::open(telling(tell, computer())).await?;
    let phone = Phone::start()?;
    phone
        .pair(&street.link(&[Address::Right], "482913")?)
        .await?;
    let asked = phone.ask("GET", "/v1/silent");
    let (answer, ()) = tokio::join!(asked, pass_the_limit(&mut arrived));
    assert_eq!(answer?.status(), 504);
    tokio::time::resume();
    let listed = phone.ask("GET", "/v1/threads").await?;
    assert_eq!(listed.status(), 200);
    let mut page = phone.open_page("/v1/silent").await?;
    pass_the_limit(&mut arrived).await;
    ends(&mut page).await;
    Ok(())
}

const THREAD: &str = "6f1c0f9e-7f0e-4d7b-9f5e-1a2b3c4d5e6f";

fn text_at<'a>(
    value: &'a serde_json::Value,
    place: &str,
) -> Option<&'a str> {
    value.pointer(place).and_then(serde_json::Value::as_str)
}

async fn offered_link(daemon: &Daemon) -> Result<PairingLink, Failure> {
    let offer = daemon.ask("POST", "/v1/pair/code", serde_json::json!({}));
    let offer = offer.await?;
    let link = text_at(&offer, "/link").ok_or("the daemon offers no link")?;
    Ok(PairingLink::parse(link)?)
}

async fn place_for_threads(daemon: &Daemon) -> Result<String, Failure> {
    let space = serde_json::json!({ "name": "work", "path": daemon.home() });
    let space = daemon.ask("POST", "/v1/spaces", space).await?;
    let id = text_at(&space, "/id").ok_or("the space has no id")?;
    Ok(format!("/v1/spaces/{id}/threads"))
}

async fn threads_of_a_new_space(daemon: &Daemon) -> Result<String, Failure> {
    let threads = place_for_threads(daemon).await?;
    let thread = serde_json::json!({ "id": THREAD });
    daemon.ask("POST", &threads, thread).await?;
    Ok(threads)
}

async fn lists_its_threads(
    daemon: &Daemon,
    phone: &Phone,
) -> TestResult {
    let threads = threads_of_a_new_space(daemon).await?;
    phone.pair(&offered_link(daemon).await?).await?;
    let listed = phone.ask("GET", &threads).await?;
    let listed: serde_json::Value = serde_json::from_slice(listed.body())?;
    let first = text_at(&listed, "/data/0/id");
    assert_eq!(first, Some(THREAD), "the thread is listed");
    Ok(())
}

async fn paired_devices(daemon: &Daemon) -> Result<usize, Failure> {
    let listed = daemon.ask("GET", "/v1/clients", serde_json::json!({}));
    let listed = listed.await?;
    let listed = listed.as_array().ok_or("the devices are no list")?;
    let is_paired = |device: &&serde_json::Value| device.get("revokedAt").is_none();
    Ok(listed.iter().filter(is_paired).count())
}

async fn opens_the_spaces(phone: &Phone) -> Result<bool, Failure> {
    Ok(phone.ask("GET", "/v1/spaces").await?.status() == 200)
}

async fn stays_one_device_however_often_it_pairs(
    daemon: &Daemon,
    phone: &Phone,
) -> TestResult {
    let tablet = Phone::start()?;
    tablet.pair(&offered_link(daemon).await?).await?;
    let before = paired_devices(daemon).await?;
    phone.pair(&offered_link(daemon).await?).await?;
    let opened = [phone, &tablet].map(opens_the_spaces);
    let opened = futures_util::future::try_join_all(opened).await?;
    assert_eq!(opened, [true, true], "the new key and the tablet's work");
    let after = paired_devices(daemon).await?;
    assert_eq!(after, before, "one entry for the phone");
    Ok(())
}

async fn is_gone_with_device_connections_off(
    daemon: &Daemon,
    phone: &Phone,
) -> TestResult {
    let link = offered_link(daemon).await?;
    let off = serde_json::json!({ "enabled": false });
    daemon.ask("PUT", "/v1/access", off).await?;
    let refused = phone.pair(&link).await;
    let is_unreachable = matches!(refused, Err(Error::HostUnreachable(_)));
    assert!(is_unreachable, "nobody answers: {refused:?}");
    Ok(())
}

#[ignore = "real-infra: a real daemon, the binary that CROWBAR_DAEMON names"]
async fn stream_of_a_paired(
    daemon: &Daemon,
    phone: &Phone,
) -> Result<(String, Page), Failure> {
    let client = phone.pair(&offered_link(daemon).await?).await?;
    let mut page = phone.open_page("/v1/stream").await?;
    let greeting = page.next().await.ok_or("the stream says nothing")??;
    assert!(greeting.is_text(), "the stream is open: {greeting:?}");
    Ok((client, page))
}

#[ignore = "real-infra: a real daemon, the binary that CROWBAR_DAEMON names"]
async fn is_told_that_it_was_removed(
    daemon: &Daemon,
    phone: &Phone,
) -> TestResult {
    let (client, mut page) = stream_of_a_paired(daemon, phone).await?;
    let removed = format!("/v1/clients/{client}");
    daemon
        .ask("DELETE", &removed, serde_json::json!({}))
        .await?;
    ends(&mut page).await;
    let told = farewell(&mut phone.open_page("/v1/stream").await?).await;
    assert_eq!(told.as_deref(), Some(KEY_REFUSED), "it was removed");
    stream_of_a_paired(daemon, phone).await?;
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: a real daemon, the binary that CROWBAR_DAEMON names"]
async fn a_real_daemon_pairs_by_its_own_link_lists_its_threads_and_tells_who_it_removed()
-> TestResult {
    let binary = std::env::var_os("CROWBAR_DAEMON").ok_or("CROWBAR_DAEMON names no daemon")?;
    let daemon = Daemon::start(binary)?;
    let phone = Phone::start()?;
    lists_its_threads(&daemon, &phone).await?;
    stays_one_device_however_often_it_pairs(&daemon, &phone).await?;
    is_told_that_it_was_removed(&daemon, &Phone::start()?).await?;
    is_gone_with_device_connections_off(&daemon, &Phone::start()?).await
}

const PAGE_BYTES: usize = 256 * 1024;
const LAST_ROWS: i64 = -86;

const LONG_CHATS: [LongChat; 4] = [
    LongChat {
        id: "00000000-0000-4000-8000-000000000001",
        calls: 200,
        letters: 700,
    },
    LongChat {
        id: "00000000-0000-4000-8000-000000000002",
        calls: 2_000,
        letters: 700,
    },
    LongChat {
        id: "00000000-0000-4000-8000-000000000003",
        calls: 10_000,
        letters: 700,
    },
    LongChat {
        id: "00000000-0000-4000-8000-000000000004",
        calls: 200,
        letters: 17_000_000,
    },
];

#[derive(Default)]
struct Answer {
    bytes: usize,
    from: u64,
    rows: Vec<u64>,
    is_whole: bool,
}

impl Answer {
    fn hear(
        &mut self,
        told: &Message,
    ) -> TestResult {
        let Message::Text(told) = told else {
            return Ok(());
        };
        let frame: serde_json::Value = serde_json::from_str(told)?;
        let number = |place: &str| frame.pointer(place).and_then(serde_json::Value::as_u64);
        self.bytes += told.len();
        self.from = number("/from").unwrap_or(self.from);
        self.rows.extend(number("/row/seq"));
        self.is_whole = text_at(&frame, "/t") == Some("synced");
        Ok(())
    }

    fn reached(&self) -> Option<u64> {
        self.rows.last().copied().filter(|row| *row > self.from)
    }
}

async fn asked_from(
    phone: &Phone,
    chat: &LongChat,
    since: i64,
) -> Result<Page, Failure> {
    let mut page = phone.open_page("/v1/stream").await?;
    page.next().await.ok_or("the stream says nothing")??;
    let scope = format!("chat:{}", chat.id);
    let ask =
        serde_json::json!({ "op": "sub", "scope": scope, "since": since, "bytes": PAGE_BYTES });
    page.send(Message::text(ask.to_string())).await?;
    Ok(page)
}

async fn listen(
    page: &mut Page,
    is_enough: impl Fn(&Answer) -> bool,
) -> Result<Answer, Failure> {
    let mut answer = Answer::default();
    while !is_enough(&answer) {
        let told = page.next().await.ok_or("the stream ended")??;
        answer.hear(&told)?;
    }
    Ok(answer)
}

async fn opens_on_its_last_rows(
    phone: &Phone,
    chat: &LongChat,
    last: u64,
) -> TestResult {
    let mut page = asked_from(phone, chat, LAST_ROWS).await?;
    let answer = listen(&mut page, |answer| answer.is_whole).await?;
    assert_eq!(answer.reached(), Some(last), "it ends with the newest row");
    let bytes = answer.bytes;
    assert!(
        bytes < 2 * PAGE_BYTES,
        "{} calls: {bytes} bytes",
        chat.calls
    );
    Ok(())
}

async fn goes_on_after_a_cut(
    phone: &Phone,
    chat: &LongChat,
    last: u64,
) -> TestResult {
    const BEFORE_THE_CUT: usize = 20;
    let mut page = asked_from(phone, chat, LAST_ROWS).await?;
    let heard = listen(&mut page, |answer| {
        answer.rows.len() >= BEFORE_THE_CUT && answer.reached().is_some()
    });
    let reached = heard.await?.reached().ok_or("no row came")?;
    drop(page);
    let mut page = asked_from(phone, chat, i64::try_from(reached)?).await?;
    let rest = listen(&mut page, |answer| answer.is_whole).await?;
    let missing: Vec<u64> = (reached + 1..=last).collect();
    assert_eq!(rest.rows, missing, "only what had not arrived is sent");
    Ok(())
}

#[tokio::test]
#[ignore = "real-infra: a real daemon, the binary that CROWBAR_DAEMON names"]
async fn the_first_answer_of_a_real_daemon_does_not_grow_with_the_chat() -> TestResult {
    let binary = std::env::var_os("CROWBAR_DAEMON").ok_or("CROWBAR_DAEMON names no daemon")?;
    let daemon = Daemon::start(binary)?;
    let phone = Phone::start()?;
    phone.pair(&offered_link(&daemon).await?).await?;
    let threads = place_for_threads(&daemon).await?;
    for chat in &LONG_CHATS {
        let thread = serde_json::json!({ "id": chat.id });
        daemon.ask("POST", &threads, thread).await?;
        let last = chat.write(&daemon)?;
        opens_on_its_last_rows(&phone, chat, last).await?;
        goes_on_after_a_cut(&phone, chat, last).await?;
    }
    Ok(())
}

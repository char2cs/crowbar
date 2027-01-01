use std::sync::Arc;

use protocol::{
    DaemonRequest, DaemonResponse, DaemonTransport, Error, ExtensionId, HostId, HttpMethod,
    PaneOrigin, RequestTarget,
};
use sha2::{Digest, Sha256};

use crate::catalog::bundle::asset::bundle_asset::BundleAsset;
use crate::catalog::bundle::asset::bundle_cache::BundleCache;
use crate::catalog::bundle::asset::mime::mime_for;

pub(crate) type Scope = (HostId, ExtensionId, String);
pub(crate) type Fetched = Box<dyn FnOnce(protocol::Result<Option<BundleAsset>>) + Send + 'static>;

const OK: u16 = 200;
const NOT_FOUND: u16 = 404;
const ETAG: &str = "etag";
const AWAY: &str = "a bundle file was answered with";
const REFUSED: &str = "bundle file does not match the digest its host recorded";

pub(crate) struct RemoteBundle {
    transport: Arc<dyn DaemonTransport>,
    cache: BundleCache,
}

impl RemoteBundle {
    pub(crate) fn new(
        transport: Arc<dyn DaemonTransport>,
        cache: BundleCache,
    ) -> Self {
        Self { transport, cache }
    }

    pub(crate) fn fetch(
        &self,
        scope: Scope,
        path: String,
        respond: Fetched,
    ) {
        let (host, extension, digest) = scope;
        let owner = (host.clone(), extension.clone());
        if let Some(asset) = self.cache.get(&owner, (&digest, &path)) {
            return respond(Ok(Some(asset)));
        }
        let request = match get_request(host, &extension, &path) {
            Ok(request) => request,
            Err(error) => return respond(Err(error)),
        };
        let cache = self.cache.clone();
        self.transport.request(
            request,
            Box::new(move |result| deliver(result, (cache, owner, digest), (path, respond))),
        );
    }
}

fn deliver(
    result: protocol::Result<DaemonResponse>,
    held: (BundleCache, (HostId, ExtensionId), String),
    (path, respond): (String, Fetched),
) {
    let (cache, owner, digest) = held;
    let checked = result.and_then(|response| verified(response, &path));
    if let Ok(Some(asset)) = &checked {
        cache.put(owner, (&digest, path), asset.clone());
    }
    respond(checked);
}

fn get_request(
    host: HostId,
    extension: &ExtensionId,
    path: &str,
) -> protocol::Result<DaemonRequest> {
    let target = RequestTarget::new(format!("/v1/ext/{extension}/ui/{path}"))?;
    let method = HttpMethod::new("GET")?;
    Ok(DaemonRequest::new(host, PaneOrigin::Core, method, target))
}

fn verified(
    response: DaemonResponse,
    path: &str,
) -> protocol::Result<Option<BundleAsset>> {
    match response.status() {
        OK => {},
        NOT_FOUND => return Ok(None),
        status => return Err(Error::HostUnavailable(format!("{AWAY} {status}").into())),
    }
    let recorded = response
        .headers()
        .iter()
        .find(|(name, _)| name.eq_ignore_ascii_case(ETAG))
        .map(|(_, value)| value.trim_matches('"').to_ascii_lowercase());
    let bytes = response.into_body();
    if recorded.as_deref() != Some(format!("{:x}", Sha256::digest(&bytes)).as_str()) {
        return Err(Error::Denied(REFUSED));
    }
    Ok(Some(BundleAsset {
        mime: mime_for(path),
        bytes,
    }))
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;
    use std::sync::mpsc;

    use protocol::{RelayEndpoint, RelayScope, Responder};

    use super::*;

    const HELLO: &[u8] = b"<p>hello</p>";

    struct Engine {
        seen: Mutex<Vec<(String, String)>>,
        answer: Mutex<Option<protocol::Result<DaemonResponse>>>,
    }

    impl DaemonTransport for Engine {
        fn request(
            &self,
            request: DaemonRequest,
            respond: Responder,
        ) {
            self.seen.lock().unwrap().push((
                request.host().to_string(),
                request.target().as_str().to_owned(),
            ));
            let answer = self.answer.lock().unwrap().take();
            respond(answer.unwrap_or(Err(Error::Timeout)));
        }

        fn relay_endpoint(
            &self,
            _scope: &RelayScope,
        ) -> protocol::Result<RelayEndpoint> {
            Err(Error::Timeout)
        }
    }

    fn engine() -> Arc<Engine> {
        Arc::new(Engine {
            seen: Mutex::new(Vec::new()),
            answer: Mutex::new(None),
        })
    }

    fn sha(bytes: &[u8]) -> String {
        format!("\"{:x}\"", Sha256::digest(bytes))
    }

    fn reply(
        status: u16,
        etag: Option<String>,
        body: &[u8],
    ) -> DaemonResponse {
        let headers = etag
            .map(|tag| ("ETag".to_owned(), tag))
            .into_iter()
            .collect();
        DaemonResponse::new(status, headers, body.to_vec())
    }

    fn fetch(
        engine: &Arc<Engine>,
        cache: &BundleCache,
        place: (&str, &str),
        answer: Option<protocol::Result<DaemonResponse>>,
    ) -> protocol::Result<Option<BundleAsset>> {
        let (host, digest) = place;
        *engine.answer.lock().unwrap() = answer;
        let transport = Arc::clone(engine) as Arc<dyn DaemonTransport>;
        let remote = RemoteBundle::new(transport, cache.clone());
        let (sender, receiver) = mpsc::channel();
        remote.fetch(
            (
                HostId::new(host).unwrap(),
                ExtensionId::new("git").unwrap(),
                digest.to_owned(),
            ),
            "index.html".into(),
            Box::new(move |result| sender.send(result).unwrap()),
        );
        receiver.recv().unwrap()
    }

    fn body_of(fetched: protocol::Result<Option<BundleAsset>>) -> Vec<u8> {
        fetched.unwrap().unwrap().bytes
    }

    #[test]
    fn a_file_is_read_from_the_named_hosts_engine_and_cached_by_digest() {
        let (engine, cache) = (engine(), BundleCache::default());
        let answer = Ok(reply(200, Some(sha(HELLO)), HELLO));
        let first = fetch(&engine, &cache, ("build-box", "d1"), Some(answer));
        assert_eq!(body_of(first), HELLO, "fetched");
        assert_eq!(
            *engine.seen.lock().unwrap(),
            [(
                "build-box".to_owned(),
                "/v1/ext/git/ui/index.html".to_owned()
            )],
            "host and route"
        );
        let again = fetch(&engine, &cache, ("build-box", "d1"), None);
        assert_eq!(body_of(again), HELLO, "served from the cache");
        assert_eq!(engine.seen.lock().unwrap().len(), 1, "no second request");
    }

    #[test]
    fn a_new_digest_or_another_host_fetches_again() {
        let (engine, cache) = (engine(), BundleCache::default());
        let first = Ok(reply(200, Some(sha(HELLO)), HELLO));
        fetch(&engine, &cache, ("a", "d1"), Some(first)).unwrap();
        let second = Ok(reply(200, Some(sha(b"v2")), b"v2"));
        let newer = fetch(&engine, &cache, ("a", "d2"), Some(second));
        assert_eq!(body_of(newer), b"v2", "a reinstall is never stale");
        let third = Ok(reply(200, Some(sha(b"v3")), b"v3"));
        let other = fetch(&engine, &cache, ("b", "d2"), Some(third));
        assert_eq!(body_of(other), b"v3", "own bundle per host");
        assert_eq!(engine.seen.lock().unwrap().len(), 3, "three fetches");
    }

    #[test]
    fn a_file_that_misses_its_recorded_digest_is_refused_and_never_cached() {
        let (engine, cache) = (engine(), BundleCache::default());
        let cases = [
            Ok(reply(200, Some(sha(b"other")), HELLO)),
            Ok(reply(200, None, HELLO)),
        ];
        for answer in cases {
            let refused = fetch(&engine, &cache, ("a", "d1"), Some(answer));
            assert!(matches!(refused, Err(Error::Denied(_))), "{refused:?}");
        }
        let after = fetch(
            &engine,
            &cache,
            ("a", "d1"),
            Some(Ok(reply(404, None, b""))),
        );
        assert!(matches!(after, Ok(None)), "nothing was cached: {after:?}");
    }

    #[test]
    fn an_engine_that_is_down_or_says_no_yields_no_bundle() {
        let (engine, cache) = (engine(), BundleCache::default());
        let missing = fetch(
            &engine,
            &cache,
            ("a", "d1"),
            Some(Ok(reply(404, None, b""))),
        );
        assert!(matches!(missing, Ok(None)), "{missing:?}");
        let down = fetch(&engine, &cache, ("a", "d1"), Some(Err(Error::Timeout)));
        assert!(matches!(down, Err(Error::Timeout)), "{down:?}");
        let away = Some(Ok(reply(503, None, b"")));
        let away = fetch(&engine, &cache, ("a", "d1"), away);
        assert!(matches!(away, Err(Error::HostUnavailable(_))), "{away:?}");
    }
}

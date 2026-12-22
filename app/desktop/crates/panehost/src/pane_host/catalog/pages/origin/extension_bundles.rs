use std::sync::Arc;

use protocol::{DaemonTransport, ExtensionId, HostId};

use crate::pane_host::catalog::pages::asset::bundle_cache::BundleCache;
use crate::pane_host::catalog::pages::asset::ui_digests::UiDigests;
use crate::pane_host::catalog::pages::origin::remote_bundle::{Fetched, RemoteBundle};

type Owner = (HostId, ExtensionId);

#[derive(Clone)]
pub struct ExtensionBundles {
    digests: Arc<dyn UiDigests>,
    cache: BundleCache,
}

impl std::fmt::Debug for ExtensionBundles {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("ExtensionBundles").finish_non_exhaustive()
    }
}

impl ExtensionBundles {
    pub fn new(digests: Arc<dyn UiDigests>) -> Self {
        Self {
            digests,
            cache: BundleCache::default(),
        }
    }

    pub(crate) fn read(
        &self,
        transport: &Arc<dyn DaemonTransport>,
        (owner, path): (Owner, String),
        respond: Fetched,
    ) {
        let remote = RemoteBundle::new(Arc::clone(transport), self.cache.clone());
        let (host, extension) = owner.clone();
        self.digests.digest(
            owner,
            Box::new(move |digest| match digest {
                Ok(Some(digest)) => remote.fetch((host, extension, digest), path, respond),
                Ok(None) => respond(Ok(None)),
                Err(error) => respond(Err(error)),
            }),
        );
    }
}

#[cfg(test)]
mod tests {
    use std::collections::HashMap;
    use std::sync::Mutex;
    use std::sync::mpsc;

    use protocol::{DaemonRequest, DaemonResponse, Error, RelayEndpoint, RelayScope, Responder};
    use sha2::{Digest, Sha256};

    use super::*;
    use crate::pane_host::catalog::pages::asset::bundle_asset::BundleAsset;
    use crate::pane_host::catalog::pages::asset::ui_digests::Found;

    const BODY: &[u8] = b"<p>review</p>";
    const DOWN: &str = "unreachable";

    struct Engines {
        seen: Mutex<Vec<String>>,
    }

    impl DaemonTransport for Engines {
        fn request(
            &self,
            request: DaemonRequest,
            respond: Responder,
        ) {
            self.seen.lock().unwrap().push(request.host().to_string());
            let etag = format!("\"{:x}\"", Sha256::digest(BODY));
            respond(Ok(DaemonResponse::new(
                200,
                vec![("etag".to_owned(), etag)],
                BODY.to_vec(),
            )));
        }

        fn relay_endpoint(
            &self,
            _scope: &RelayScope,
        ) -> protocol::Result<RelayEndpoint> {
            Err(Error::Timeout)
        }
    }

    struct Recorded(Mutex<HashMap<Owner, String>>);

    impl UiDigests for Recorded {
        fn digest(
            &self,
            owner: Owner,
            found: Found,
        ) {
            match self.0.lock().unwrap().get(&owner) {
                Some(digest) if digest == DOWN => found(Err(Error::Timeout)),
                digest => found(Ok(digest.cloned())),
            }
        }
    }

    fn owner(host: &str) -> Owner {
        (HostId::new(host).unwrap(), ExtensionId::new("git").unwrap())
    }

    fn read(
        bundles: &ExtensionBundles,
        transport: &Arc<dyn DaemonTransport>,
        host: &str,
    ) -> Option<BundleAsset> {
        asked(bundles, transport, host).unwrap()
    }

    fn asked(
        bundles: &ExtensionBundles,
        transport: &Arc<dyn DaemonTransport>,
        host: &str,
    ) -> protocol::Result<Option<BundleAsset>> {
        let (sender, receiver) = mpsc::channel();
        bundles.read(
            transport,
            (owner(host), "index.html".into()),
            Box::new(move |result| sender.send(result).unwrap()),
        );
        receiver.recv().unwrap()
    }

    #[test]
    fn only_a_recorded_extension_on_its_own_host_has_a_bundle_and_an_unreachable_one_errors() {
        let engines = Arc::new(Engines {
            seen: Mutex::new(Vec::new()),
        });
        let transport = Arc::clone(&engines) as Arc<dyn DaemonTransport>;
        let recorded = Arc::new(Recorded(Mutex::new(HashMap::new())));
        let bundles = ExtensionBundles::new(Arc::clone(&recorded) as Arc<dyn UiDigests>);
        assert!(read(&bundles, &transport, "a").is_none(), "unrecorded");
        recorded.0.lock().unwrap().insert(owner("a"), "d1".into());
        assert_eq!(read(&bundles, &transport, "a").unwrap().bytes, BODY);
        assert!(read(&bundles, &transport, "b").is_none(), "another host");
        recorded.0.lock().unwrap().clear();
        assert!(read(&bundles, &transport, "a").is_none(), "forgotten");
        recorded.0.lock().unwrap().insert(owner("c"), DOWN.into());
        let unreachable = asked(&bundles, &transport, "c");
        assert!(matches!(unreachable, Err(Error::Timeout)), "unreachable");
        assert_eq!(*engines.seen.lock().unwrap(), ["a"], "only host a asked");
    }

    #[test]
    fn a_host_with_nothing_recorded_serves_no_bundle() {
        let transport = Arc::new(Engines {
            seen: Mutex::new(Vec::new()),
        }) as Arc<dyn DaemonTransport>;
        assert!(
            read(
                &crate::test_support::no_extension_bundles(),
                &transport,
                "a"
            )
            .is_none()
        );
    }
}

use std::collections::HashMap;
use std::sync::{Arc, PoisonError, RwLock};

use protocol::{DaemonTransport, ExtensionId, HostId};

use crate::catalog::pages::bundle_cache::BundleCache;
use crate::catalog::pages::remote_bundle::{Fetched, RemoteBundle};

type Owner = (HostId, ExtensionId);
type Digests = Arc<RwLock<HashMap<Owner, String>>>;

#[derive(Clone, Default)]
pub struct ExtensionBundles {
    digests: Digests,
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
    pub fn publish(
        &self,
        owner: Owner,
        digest: String,
    ) {
        self.digests
            .write()
            .unwrap_or_else(PoisonError::into_inner)
            .insert(owner, digest);
    }

    pub fn retire(
        &self,
        owner: &Owner,
    ) {
        self.digests
            .write()
            .unwrap_or_else(PoisonError::into_inner)
            .remove(owner);
    }

    pub(crate) fn read(
        &self,
        transport: &Arc<dyn DaemonTransport>,
        (owner, path): (Owner, String),
        respond: Fetched,
    ) {
        let digest = self
            .digests
            .read()
            .unwrap_or_else(PoisonError::into_inner)
            .get(&owner)
            .cloned();
        let Some(digest) = digest else {
            return respond(Ok(None));
        };
        let (host, extension) = owner;
        RemoteBundle::new(Arc::clone(transport), self.cache.clone()).fetch(
            (host, extension, digest),
            path,
            respond,
        );
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;
    use std::sync::mpsc;

    use protocol::{DaemonRequest, DaemonResponse, Error, RelayEndpoint, RelayScope, Responder};
    use sha2::{Digest, Sha256};

    use super::*;
    use crate::catalog::pages::bundle_asset::BundleAsset;

    const BODY: &[u8] = b"<p>review</p>";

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

    fn owner(host: &str) -> Owner {
        (HostId::new(host).unwrap(), ExtensionId::new("git").unwrap())
    }

    fn read(
        bundles: &ExtensionBundles,
        transport: &Arc<dyn DaemonTransport>,
        host: &str,
    ) -> Option<BundleAsset> {
        let (sender, receiver) = mpsc::channel();
        bundles.read(
            transport,
            (owner(host), "index.html".into()),
            Box::new(move |result| sender.send(result.unwrap()).unwrap()),
        );
        receiver.recv().unwrap()
    }

    #[test]
    fn only_a_published_extension_on_its_own_host_has_a_bundle() {
        let engines = Arc::new(Engines {
            seen: Mutex::new(Vec::new()),
        });
        let transport = Arc::clone(&engines) as Arc<dyn DaemonTransport>;
        let bundles = ExtensionBundles::default();
        assert!(read(&bundles, &transport, "a").is_none(), "unpublished");
        bundles.publish(owner("a"), "d1".into());
        let published = read(&bundles.clone(), &transport, "a");
        assert_eq!(published.unwrap().bytes, BODY, "published");
        assert!(read(&bundles, &transport, "b").is_none(), "another host");
        bundles.retire(&owner("a"));
        assert!(read(&bundles, &transport, "a").is_none(), "retired");
        assert_eq!(*engines.seen.lock().unwrap(), ["a"], "only host a asked");
    }
}

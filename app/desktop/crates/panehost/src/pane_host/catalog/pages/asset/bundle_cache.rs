use std::collections::HashMap;
use std::sync::{Arc, Mutex, PoisonError};

use protocol::{ExtensionId, HostId};

use crate::pane_host::catalog::pages::asset::bundle_asset::BundleAsset;

type Owner = (HostId, ExtensionId);
type Files = HashMap<String, BundleAsset>;
type Held = HashMap<Owner, (String, Files)>;

#[derive(Clone, Default)]
pub(crate) struct BundleCache {
    held: Arc<Mutex<Held>>,
}

impl BundleCache {
    pub(crate) fn get(
        &self,
        owner: &Owner,
        (digest, path): (&str, &str),
    ) -> Option<BundleAsset> {
        let held = self.held.lock().unwrap_or_else(PoisonError::into_inner);
        let (stored, files) = held.get(owner)?;
        if stored != digest {
            return None;
        }
        files.get(path).cloned()
    }

    pub(crate) fn put(
        &self,
        owner: Owner,
        (digest, path): (&str, String),
        asset: BundleAsset,
    ) {
        let mut held = self.held.lock().unwrap_or_else(PoisonError::into_inner);
        let (stored, files) = held
            .entry(owner)
            .or_insert_with(|| (digest.to_owned(), Files::new()));
        if stored != digest {
            digest.clone_into(stored);
            files.clear();
        }
        files.insert(path, asset);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn owner(
        host: &str,
        extension: &str,
    ) -> Owner {
        (
            HostId::new(host).unwrap(),
            ExtensionId::new(extension).unwrap(),
        )
    }

    fn asset(bytes: &[u8]) -> BundleAsset {
        BundleAsset {
            mime: "text/html",
            bytes: bytes.to_vec(),
        }
    }

    #[test]
    fn a_file_is_served_only_for_the_digest_and_owner_it_was_cached_under() {
        let cache = BundleCache::default();
        cache.put(owner("a", "git"), ("d1", "x.html".into()), asset(b"one"));
        let cases = [
            (owner("a", "git"), "d1", "x.html", Some(asset(b"one"))),
            (owner("a", "git"), "d2", "x.html", None),
            (owner("b", "git"), "d1", "x.html", None),
            (owner("a", "board"), "d1", "x.html", None),
            (owner("a", "git"), "d1", "y.html", None),
        ];
        for (who, digest, path, expected) in cases {
            assert_eq!(
                cache.get(&who, (digest, path)),
                expected,
                "{who:?} {digest} {path}"
            );
        }
    }

    #[test]
    fn a_new_digest_replaces_every_file_of_the_old_one() {
        let cache = BundleCache::default();
        cache.put(owner("a", "git"), ("d1", "x.html".into()), asset(b"one"));
        cache.put(owner("a", "git"), ("d2", "y.html".into()), asset(b"two"));
        let git = owner("a", "git");
        assert_eq!(cache.get(&git, ("d1", "x.html")), None, "old digest");
        assert_eq!(cache.get(&git, ("d2", "x.html")), None, "old file");
        assert_eq!(
            cache.get(&git, ("d2", "y.html")),
            Some(asset(b"two")),
            "new file"
        );
    }

    #[test]
    fn two_hosts_keep_their_own_versions() {
        let cache = BundleCache::default();
        cache.put(owner("a", "git"), ("d1", "x.html".into()), asset(b"one"));
        cache.put(owner("b", "git"), ("d2", "x.html".into()), asset(b"two"));
        assert_eq!(
            cache.get(&owner("a", "git"), ("d1", "x.html")),
            Some(asset(b"one"))
        );
        assert_eq!(
            cache.get(&owner("b", "git"), ("d2", "x.html")),
            Some(asset(b"two"))
        );
    }
}

use std::collections::{HashMap, HashSet};
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::{ExtensionId, HostId};

type Owner = (HostId, ExtensionId);
type Declared = HashMap<Owner, HashSet<String>>;

#[derive(Debug, Clone, Default)]
pub struct DeclaredItems {
    entries: Arc<Mutex<Declared>>,
}

impl DeclaredItems {
    pub fn declare(
        &self,
        owner: Owner,
        ids: impl IntoIterator<Item = String>,
    ) {
        self.lock().insert(owner, ids.into_iter().collect());
    }

    #[must_use]
    pub fn declares(
        &self,
        owner: &Owner,
        id: &str,
    ) -> bool {
        self.lock().get(owner).is_some_and(|ids| ids.contains(id))
    }

    fn lock(&self) -> MutexGuard<'_, Declared> {
        self.entries.lock().unwrap_or_else(PoisonError::into_inner)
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

    #[test]
    fn an_item_is_declared_only_for_the_host_and_extension_that_declared_it() {
        let items = DeclaredItems::default();
        items.declare(owner("local", "git"), ["git.lock".to_owned()]);
        let cases = [
            (owner("local", "git"), "git.lock", true),
            (owner("local", "git"), "git.unlock", false),
            (owner("local", "draw"), "git.lock", false),
            (owner("build-box", "git"), "git.lock", false),
        ];
        for (who, id, expected) in cases {
            assert_eq!(items.declares(&who, id), expected, "{who:?} {id}");
        }
    }

    #[test]
    fn declaring_again_replaces_the_earlier_ids_and_clones_share_them() {
        let items = DeclaredItems::default();
        let copy = items.clone();
        items.declare(owner("local", "git"), ["a".to_owned()]);
        copy.declare(owner("local", "git"), ["b".to_owned()]);
        let who = owner("local", "git");
        assert_eq!(
            (items.declares(&who, "a"), items.declares(&who, "b")),
            (false, true)
        );
    }
}

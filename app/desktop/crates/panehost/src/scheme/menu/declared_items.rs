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
        host: &HostId,
        items: impl IntoIterator<Item = (ExtensionId, Vec<String>)>,
    ) {
        let mut held = self.lock();
        held.retain(|(owner, _), _| owner != host);
        held.extend(
            items
                .into_iter()
                .map(|(extension, ids)| ((host.clone(), extension), ids.into_iter().collect())),
        );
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

    fn declared(
        extension: &str,
        ids: &[&str],
    ) -> (ExtensionId, Vec<String>) {
        (
            ExtensionId::new(extension).unwrap(),
            ids.iter().map(|id| (*id).to_owned()).collect(),
        )
    }

    #[test]
    fn an_item_is_declared_only_for_the_host_and_extension_that_declared_it() {
        let items = DeclaredItems::default();
        let local = HostId::new("local").unwrap();
        items.declare(&local, [declared("git", &["git.lock"])]);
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
    fn declaring_a_host_again_replaces_all_its_earlier_extensions_and_leaves_other_hosts() {
        let items = DeclaredItems::default();
        let copy = items.clone();
        let (local, lab) = (HostId::new("local").unwrap(), HostId::new("lab").unwrap());
        items.declare(&local, [declared("git", &["a"]), declared("draw", &["x"])]);
        items.declare(&lab, [declared("git", &["a"])]);
        copy.declare(&local, [declared("git", &["b"])]);
        let cases = [
            (owner("local", "git"), "a", false),
            (owner("local", "git"), "b", true),
            (owner("local", "draw"), "x", false),
            (owner("lab", "git"), "a", true),
        ];
        for (who, id, expected) in cases {
            assert_eq!(items.declares(&who, id), expected, "{who:?} {id}");
        }
    }
}

use std::collections::HashMap;
use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::{ExtensionId, HostId};

type Owner = (HostId, ExtensionId);

#[derive(Debug, Clone, Default)]
pub struct Installs {
    held: Arc<Mutex<HashMap<Owner, String>>>,
}

impl Installs {
    pub fn declare(
        &self,
        host: &HostId,
        installs: impl IntoIterator<Item = (ExtensionId, String)>,
    ) {
        let mut held = self.lock();
        held.retain(|(owner, _), _| owner != host);
        held.extend(
            installs
                .into_iter()
                .map(|(extension, install)| ((host.clone(), extension), install)),
        );
    }

    #[must_use]
    pub fn of(
        &self,
        owner: &Owner,
    ) -> String {
        self.lock().get(owner).cloned().unwrap_or_default()
    }

    fn lock(&self) -> MutexGuard<'_, HashMap<Owner, String>> {
        self.held.lock().unwrap_or_else(PoisonError::into_inner)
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

    fn install(
        extension: &str,
        install: &str,
    ) -> (ExtensionId, String) {
        (ExtensionId::new(extension).unwrap(), install.to_owned())
    }

    #[test]
    fn a_declared_install_belongs_to_its_host_and_extension_and_a_redeclared_host_forgets_the_rest()
    {
        let installs = Installs::default();
        let box_host = HostId::new("build-box").unwrap();
        let local = HostId::new("local").unwrap();
        installs.declare(&box_host, [install("git", "a1"), install("draw", "b1")]);
        installs.declare(&local, [install("git", "c1")]);
        let cases = [
            (owner("build-box", "git"), "a1"),
            (owner("build-box", "draw"), "b1"),
            (owner("local", "git"), "c1"),
            (owner("local", "draw"), ""),
        ];
        for (who, want) in &cases {
            assert_eq!(installs.of(who), *want, "{who:?}");
        }
        installs.declare(&box_host, [install("git", "a2")]);
        assert_eq!(installs.of(&owner("build-box", "git")), "a2", "reinstalled");
        assert_eq!(installs.of(&owner("build-box", "draw")), "", "gone");
        assert_eq!(installs.of(&owner("local", "git")), "c1", "other host kept");
    }
}

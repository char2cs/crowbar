use super::keychain::os::Os;
use super::keychain::vault::Vault;
use super::store::Store;
use crate::host::token_error::TokenError;

const SERVICE: &str = "crowbar-desktop";

pub(crate) struct Keyring(Vault<Os>);

impl Default for Keyring {
    fn default() -> Self {
        Self(Vault::new(Os::new(SERVICE)))
    }
}

impl Store for Keyring {
    fn get(
        &self,
        host_id: &str,
    ) -> Result<Option<String>, TokenError> {
        self.0.get(host_id)
    }

    fn set(
        &self,
        host_id: &str,
        token: &str,
    ) -> Result<(), TokenError> {
        self.0.set(host_id, token)
    }

    fn delete(
        &self,
        host_id: &str,
    ) -> Result<(), TokenError> {
        self.0.delete(host_id)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    #[ignore = "needs the OS keychain"]
    fn the_production_store_roundtrips_against_the_real_keychain() {
        let store = Keyring::default();
        let host_id = "crowbar-desktop-test-task3-keychain-roundtrip";
        store.delete(host_id).unwrap();
        assert_eq!(store.get(host_id).unwrap(), None);
        store.set(host_id, "sometoken").unwrap();
        assert_eq!(store.get(host_id).unwrap(), Some("sometoken".to_owned()));
        store.delete(host_id).unwrap();
        assert_eq!(store.get(host_id).unwrap(), None);
    }
}

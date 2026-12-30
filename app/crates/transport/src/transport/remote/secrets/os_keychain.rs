#[cfg(not(target_os = "ios"))]
mod desktop_items;
#[cfg(target_os = "ios")]
mod ios_items;

#[cfg(not(target_os = "ios"))]
use desktop_items as items;
#[cfg(target_os = "ios")]
use ios_items as items;

use crate::error::Error;
use crate::transport::remote::secrets::keychain::Keychain;
use crate::transport::remote::secrets::read_error::ReadError;

#[cfg(not(target_os = "ios"))]
const DESKTOP_SERVICE: &str = "crowbar-desktop";
#[cfg(target_os = "ios")]
const PHONE_SERVICE: &str = "crowbar-mobile";

#[derive(Debug, Clone, Copy)]
pub struct OsKeychain {
    service: &'static str,
}

impl OsKeychain {
    #[cfg(not(target_os = "ios"))]
    #[must_use]
    pub const fn desktop() -> Self {
        Self {
            service: DESKTOP_SERVICE,
        }
    }

    #[cfg(target_os = "ios")]
    #[must_use]
    pub const fn phone() -> Self {
        Self {
            service: PHONE_SERVICE,
        }
    }
}

impl Keychain for OsKeychain {
    fn read(
        &self,
        host_id: &str,
    ) -> Result<Option<String>, ReadError> {
        items::read(self.service, host_id)
    }

    fn write(
        &self,
        host_id: &str,
        entry: &str,
    ) -> Result<(), Error> {
        items::write(self.service, host_id, entry)
    }

    fn remove(
        &self,
        host_id: &str,
    ) -> Result<(), Error> {
        items::remove(self.service, host_id)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[cfg(not(target_os = "ios"))]
    #[test]
    fn the_desktop_keeps_its_items_where_they_have_always_been() {
        assert_eq!(OsKeychain::desktop().service, "crowbar-desktop");
    }

    #[cfg(target_os = "ios")]
    #[test]
    fn the_phone_has_items_of_its_own() {
        assert_eq!(OsKeychain::phone().service, "crowbar-mobile");
    }
}

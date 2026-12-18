pub(in crate::host::token) mod keychain_token_store;
pub(in crate::host::token) mod os_keychain;
mod read_error;

use read_error::ReadError;
use crate::host::error::TokenError;

pub(in crate::host::token) trait Keychain: Send + Sync {
    fn read(
        &self,
        host_id: &str,
    ) -> Result<Option<String>, ReadError>;
    fn write(
        &self,
        host_id: &str,
        token: &str,
    ) -> Result<(), TokenError>;
    fn remove(
        &self,
        host_id: &str,
    ) -> Result<(), TokenError>;
}

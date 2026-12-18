pub(in crate::host::token) mod os;
mod read_error;
pub(in crate::host::token) mod vault;

use crate::host::error::TokenError;
use read_error::ReadError;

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

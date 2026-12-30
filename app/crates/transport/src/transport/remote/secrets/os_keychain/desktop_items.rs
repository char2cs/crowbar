use crate::error::Error;
use crate::transport::remote::secrets::read_error::ReadError;

pub(crate) fn read(
    service: &str,
    host_id: &str,
) -> Result<Option<String>, ReadError> {
    let entry = keyring::Entry::new(service, host_id).map_err(|e| read_error(&e))?;
    match entry.get_password() {
        Ok(secret) => Ok(Some(secret)),
        Err(keyring::Error::NoEntry) => Ok(None),
        Err(e) => Err(read_error(&e)),
    }
}

pub(crate) fn write(
    service: &str,
    host_id: &str,
    entry: &str,
) -> Result<(), Error> {
    let item = keyring::Entry::new(service, host_id).map_err(|e| store_error(&e))?;
    item.set_password(entry).map_err(|e| store_error(&e))
}

pub(crate) fn remove(
    service: &str,
    host_id: &str,
) -> Result<(), Error> {
    let item = keyring::Entry::new(service, host_id).map_err(|e| store_error(&e))?;
    match item.delete_credential() {
        Ok(()) | Err(keyring::Error::NoEntry) => Ok(()),
        Err(e) => Err(store_error(&e)),
    }
}

fn is_denial(error: &keyring::Error) -> bool {
    match error {
        keyring::Error::NoStorageAccess(_) => false,
        #[cfg(target_os = "macos")]
        keyring::Error::PlatformFailure(source) => source
            .downcast_ref::<security_framework::base::Error>()
            .is_none_or(|e| !is_transient_status(e.code())),
        #[cfg(not(target_os = "macos"))]
        keyring::Error::PlatformFailure(_) => false,
        _ => true,
    }
}

#[cfg(target_os = "macos")]
const TRANSIENT_STATUSES: [i32; 5] = [-25308, -25291, -25292, -25294, -25295];

#[cfg(target_os = "macos")]
fn is_transient_status(code: i32) -> bool {
    TRANSIENT_STATUSES.contains(&code)
}

fn read_error(error: &keyring::Error) -> ReadError {
    ReadError {
        message: error.to_string(),
        denied: is_denial(error),
    }
}

fn store_error(error: &keyring::Error) -> Error {
    Error::Store(error.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_an_unknown_failure_class_is_remembered_as_a_denial() {
        let locked = keyring::Error::NoStorageAccess("locked".into());
        assert!(!is_denial(&locked));
        assert!(is_denial(&keyring::Error::NoEntry));
        assert!(is_denial(&keyring::Error::TooLong("x".into(), 1)));
    }
}

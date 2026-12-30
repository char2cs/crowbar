use security_framework::access_control::{ProtectionMode, SecAccessControl};
use security_framework::base::Error as KeychainError;
use security_framework::passwords::{
    PasswordOptions, delete_generic_password_options, generic_password,
    set_generic_password_options,
};

use crate::error::Error;
use crate::transport::remote::secrets::read_error::ReadError;

const ITEM_NOT_FOUND: i32 = -25300;
const NO_FURTHER_CONDITION: usize = 0;

pub(crate) fn read(
    service: &str,
    host_id: &str,
) -> Result<Option<String>, ReadError> {
    let secret = match generic_password(device_only(service, host_id)) {
        Ok(secret) => secret,
        Err(error) if is_missing(error) => return Ok(None),
        Err(error) => return Err(read_error(&error)),
    };
    String::from_utf8(secret)
        .map(Some)
        .map_err(|error| read_error(&error.utf8_error()))
}

pub(crate) fn write(
    service: &str,
    host_id: &str,
    entry: &str,
) -> Result<(), Error> {
    let options = match generic_password(device_only(service, host_id)) {
        Ok(_) => Ok(device_only(service, host_id)),
        Err(error) if is_missing(error) => after_first_unlock(service, host_id),
        Err(error) => Err(error),
    };
    options
        .and_then(|options| set_generic_password_options(entry.as_bytes(), options))
        .map_err(store_error)
}

pub(crate) fn remove(
    service: &str,
    host_id: &str,
) -> Result<(), Error> {
    match delete_generic_password_options(device_only(service, host_id)) {
        Err(error) if !is_missing(error) => Err(store_error(error)),
        _ => Ok(()),
    }
}

fn device_only(
    service: &str,
    host_id: &str,
) -> PasswordOptions {
    let mut options = PasswordOptions::new_generic_password(service, host_id);
    options.set_access_synchronized(Some(false));
    options
}

fn after_first_unlock(
    service: &str,
    host_id: &str,
) -> Result<PasswordOptions, KeychainError> {
    let access = SecAccessControl::create_with_protection(
        Some(ProtectionMode::AccessibleAfterFirstUnlockThisDeviceOnly),
        NO_FURTHER_CONDITION,
    )?;
    let mut options = device_only(service, host_id);
    options.set_access_control(access);
    Ok(options)
}

fn is_missing(error: KeychainError) -> bool {
    error.code() == ITEM_NOT_FOUND
}

fn read_error(error: &impl ToString) -> ReadError {
    ReadError {
        message: error.to_string(),
        denied: false,
    }
}

fn store_error(error: KeychainError) -> Error {
    Error::Store(error.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_missing_item_reads_as_none_and_a_locked_phone_is_asked_again() {
        let locked = KeychainError::from_code(-25308);
        assert!(is_missing(KeychainError::from_code(-25300)));
        assert!(!is_missing(locked));
        assert!(!read_error(&locked).denied);
    }
}

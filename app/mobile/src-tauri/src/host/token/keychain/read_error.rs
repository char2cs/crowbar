use crate::host::token::keychain::read_failure::ReadFailure;
use crate::host::token_error::TokenError;

pub(in crate::host::token) struct ReadError {
    pub(in crate::host::token) error: TokenError,
    pub(in crate::host::token) failure: ReadFailure,
}

impl ReadError {
    pub(in crate::host::token) fn from_keyring(error: keyring::Error) -> Self {
        let failure = ReadFailure::of(&error);
        Self {
            error: TokenError::new(error),
            failure,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_read_failure_keeps_the_keychain_text_and_its_class() {
        let cases = [
            (keyring::Error::NoEntry, ReadFailure::Denied),
            (
                keyring::Error::NoStorageAccess("locked".into()),
                ReadFailure::Transient,
            ),
        ];
        for (error, failure) in cases {
            let text = error.to_string();
            let read = ReadError::from_keyring(error);
            assert_eq!(read.failure, failure, "{text}");
            assert_eq!(read.error.to_string(), text);
        }
    }
}

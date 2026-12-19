use crate::host::error::TokenError;

pub(in crate::host::token) struct ReadError {
    pub(in crate::host::token) error: TokenError,
    pub(in crate::host::token) failure: ReadFailure,
}

#[derive(Debug, PartialEq, Eq)]
pub(in crate::host::token) enum ReadFailure {
    Denied,
    Transient,
}

impl ReadError {
    pub(in crate::host::token) fn from_keyring(error: keyring::Error) -> Self {
        let failure = if is_denial(&error) {
            ReadFailure::Denied
        } else {
            ReadFailure::Transient
        };
        Self {
            error: TokenError::new(error),
            failure,
        }
    }
}

fn is_denial(error: &keyring::Error) -> bool {
    !matches!(
        error,
        keyring::Error::NoStorageAccess(_) | keyring::Error::PlatformFailure(_)
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_clearly_transient_failures_are_not_a_denial() {
        let cases = [
            (keyring::Error::NoEntry, ReadFailure::Denied),
            (
                keyring::Error::PlatformFailure("boom".into()),
                ReadFailure::Transient,
            ),
            (
                keyring::Error::NoStorageAccess("locked".into()),
                ReadFailure::Transient,
            ),
            (keyring::Error::BadEncoding(vec![0xff]), ReadFailure::Denied),
        ];
        for (error, failure) in cases {
            let text = error.to_string();
            let read = ReadError::from_keyring(error);
            assert_eq!(read.failure, failure, "{text}");
            assert_eq!(read.error.to_string(), text);
        }
    }
}

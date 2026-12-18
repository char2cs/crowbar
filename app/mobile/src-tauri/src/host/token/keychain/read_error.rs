use crate::host::error::TokenError;

pub(in crate::host::token) struct ReadError {
    pub(in crate::host::token) error: TokenError,
    pub(in crate::host::token) denied: bool,
}

impl ReadError {
    pub(in crate::host::token) fn from_keyring(error: keyring::Error) -> Self {
        let denied = is_denial(&error);
        Self {
            error: TokenError::new(error),
            denied,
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
            (keyring::Error::NoEntry, true),
            (keyring::Error::PlatformFailure("boom".into()), false),
            (keyring::Error::NoStorageAccess("locked".into()), false),
            (keyring::Error::BadEncoding(vec![0xff]), true),
        ];
        for (error, denied) in cases {
            let text = error.to_string();
            let read = ReadError::from_keyring(error);
            assert_eq!(read.denied, denied, "{text}");
            assert_eq!(read.error.to_string(), text);
        }
    }
}

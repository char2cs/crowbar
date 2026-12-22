#[derive(Debug, PartialEq, Eq)]
pub(in crate::host::token) enum ReadFailure {
    Denied,
    Transient,
}

impl ReadFailure {
    pub(in crate::host::token) fn of(error: &keyring::Error) -> Self {
        if is_denial(error) {
            return Self::Denied;
        }
        Self::Transient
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
            assert_eq!(ReadFailure::of(&error), failure, "{error}");
        }
    }
}

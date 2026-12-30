use thiserror::Error;

#[derive(Debug, Error, PartialEq, Eq)]
#[non_exhaustive]
pub enum LinkError {
    #[error("this is not a Crowbar pairing link")]
    NotPairing,
    #[error("the link names no address")]
    NoAddress,
    #[error("the link names more than {0} addresses")]
    TooManyAddresses(usize),
    #[error("the address in the link is wrong: {0}")]
    Address(String),
    #[error("the code in the link is not 6 digits")]
    Code,
    #[error("the fingerprint in the link is not 64 hex digits")]
    Fingerprint,
}

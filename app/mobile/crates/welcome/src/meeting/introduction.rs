use transport::PairingLink;

#[derive(Debug, Clone)]
pub(crate) enum Introduction {
    Scanned(Box<PairingLink>),
    Sent(Box<PairingLink>),
    Address {
        endpoint: String,
        fingerprint: String,
    },
}

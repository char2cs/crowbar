use transport::PairingLink;

#[derive(Debug, Clone)]
pub(crate) enum Introduction {
    Link(Box<PairingLink>),
    Address {
        endpoint: String,
        fingerprint: String,
    },
}

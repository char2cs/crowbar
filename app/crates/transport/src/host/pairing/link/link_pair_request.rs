use crate::host::pairing::link::pairing_link::PairingLink;

#[derive(Debug, Clone, Copy)]
pub struct LinkPairRequest<'a> {
    pub host_id: &'a str,
    pub link: &'a PairingLink,
    pub name: &'a str,
}

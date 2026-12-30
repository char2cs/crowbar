use crate::host::hosts::Endpoint;
use crate::transport::{CertificateDigest, Channel};

pub(crate) struct Greeted {
    pub(crate) endpoint: Endpoint,
    pub(crate) channel: Channel,
    pub(crate) pin: CertificateDigest,
}

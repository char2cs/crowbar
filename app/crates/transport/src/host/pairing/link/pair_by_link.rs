use std::sync::Arc;

use http::StatusCode;
use protocol::HostId;

use crate::error::Error;
use crate::host::hosts::{HostRegistry, check_registrable};
use crate::host::pairing::greeting::{greeted, within_deadline};
use crate::host::pairing::link::link_pair_request::LinkPairRequest;
use crate::host::pairing::link::pairing_link::PairingLink;
use crate::host::pairing::redemption::{Redeemed, keep, redeem};
use crate::transport::TokenStore;

pub async fn pair_by_link(
    registry: &Arc<HostRegistry>,
    tokens: &Arc<dyn TokenStore>,
    request: &LinkPairRequest<'_>,
) -> Result<String, Error> {
    let host_id = HostId::new(request.host_id)?;
    check_registrable(&host_id)?;
    let redeemed = redeemed(request.link, request.name).await?;
    let known = request.link.known_at(redeemed.endpoint.clone());
    keep(registry, tokens, (host_id, known), redeemed).await
}

async fn redeemed(
    link: &PairingLink,
    name: &str,
) -> Result<Redeemed, Error> {
    let named: Vec<String> = link.addresses().iter().map(ToString::to_string).collect();
    let greeted = within_deadline(&named.join(", "), greeted(link.hosts())).await?;
    let endpoint = greeted.endpoint.clone();
    within_deadline(&endpoint, redeem(greeted, link.code(), name))
        .await
        .map_err(told_apart)
}

fn told_apart(error: Error) -> Error {
    let Error::Refused { status, .. } = &error else {
        return error;
    };
    match StatusCode::from_u16(*status) {
        Ok(StatusCode::UNAUTHORIZED) => Error::CodeRefused,
        Ok(StatusCode::CONFLICT) => Error::DeviceConnectionsOff,
        _ => error,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const CASES: [(u16, &str); 3] = [
        (401, "the pairing code is used or too old"),
        (409, "device connections are off on this computer"),
        (429, "the host refused (429): try again shortly"),
    ];

    fn refused(status: u16) -> Error {
        Error::Refused {
            status,
            reason: "try again shortly".into(),
        }
    }

    #[test]
    fn a_refused_code_and_closed_connections_are_told_apart() {
        for (status, wanted) in CASES {
            let error = told_apart(refused(status));
            assert_eq!(error.to_string(), wanted);
        }
    }
}

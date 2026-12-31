use http::{Method, Request, header};

use crate::error::Error;
use crate::host::pairing::greeting::within_deadline;
use crate::host::pairing::redemption::redeemed::Redeemed;
use crate::transport::{Credential, REMOTE_BODY_LIMIT, bearer, send};

pub(crate) async fn revoke(
    redeemed: &mut Redeemed,
    held: Option<&Credential>,
) -> Result<(), Error> {
    let own = redeemed.credential.clone();
    let Some(held) = held.filter(|held| held.pin() == own.pin()) else {
        return revoke_with(&own, redeemed).await;
    };
    if revoke_with(held, redeemed).await.is_ok() {
        return Ok(());
    }
    revoke_with(&own, redeemed).await
}

async fn revoke_with(
    key: &Credential,
    redeemed: &mut Redeemed,
) -> Result<(), Error> {
    let endpoint = redeemed.endpoint.clone();
    within_deadline(&endpoint, ask_to_revoke(key, redeemed)).await
}

async fn ask_to_revoke(
    key: &Credential,
    redeemed: &mut Redeemed,
) -> Result<(), Error> {
    let exchange_failed = |source| Error::PairExchange {
        endpoint: redeemed.endpoint.to_string(),
        source: Box::new(source),
    };
    let request = request(&redeemed.client_id, key).map_err(exchange_failed)?;
    let response = send(&mut redeemed.channel, request, REMOTE_BODY_LIMIT)
        .await
        .map_err(exchange_failed)?;
    if response.status().is_success() {
        return Ok(());
    }
    Err(Error::Refused {
        status: response.status().as_u16(),
        reason: "revoke declined".to_owned(),
    })
}

fn request(
    client_id: &str,
    key: &Credential,
) -> Result<Request<Vec<u8>>, Error> {
    let request = Request::builder()
        .method(Method::DELETE)
        .uri(format!("/v1/clients/{client_id}"))
        .header(header::AUTHORIZATION, bearer(key.token())?);
    request.body(Vec::new()).map_err(Error::bad_request)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_device_is_revoked_with_the_key_that_is_given() {
        let key = Credential::new("tok-1".into(), [1; 32]);
        let request = request("c1", &key).unwrap();
        assert_eq!(request.method(), Method::DELETE);
        assert_eq!(request.uri(), "/v1/clients/c1");
        assert_eq!(request.headers()[header::AUTHORIZATION], "Bearer tok-1");
    }
}

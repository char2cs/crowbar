mod admission;
mod claim;
mod redeemed;
mod settling;

pub(crate) use claim::Claim;
pub(crate) use redeemed::Redeemed;
pub(crate) use settling::Book;
pub use settling::Joined;

use http::{Method, Request, Response, header};

use crate::error::Error;
use crate::host::pairing::greeted::Greeted;
use crate::host::pairing::link::computer_name;
use crate::host::pairing::redemption::admission::Admission;
use crate::transport::{Credential, REMOTE_BODY_LIMIT, bearer, send};

pub(crate) async fn redeem(
    greeted: Greeted,
    claim: Claim,
) -> Result<Redeemed, Error> {
    let Greeted {
        endpoint,
        mut channel,
        pin,
    } = greeted;
    let exchange_failed = |source| Error::PairExchange {
        endpoint: endpoint.to_string(),
        source: Box::new(source),
    };
    let body = serde_json::json!({ "code": claim.code, "name": claim.name }).to_string();
    let held = claim.held.filter(|held| held.pin() == pin);
    let held = held.map(|held| bearer(held.token()));
    let request = Request::builder()
        .method(Method::POST)
        .uri("/v1/pair")
        .header(header::CONTENT_TYPE, "application/json");
    let request = match held.transpose()? {
        Some(key) => request.header(header::AUTHORIZATION, key),
        None => request,
    };
    let request = request
        .body(body.into_bytes())
        .map_err(|e| exchange_failed(Error::bad_request(e)))?;
    let response = send(&mut channel, request, REMOTE_BODY_LIMIT)
        .await
        .map_err(exchange_failed)?;
    let admission = admission(&response)?;
    Ok(Redeemed {
        credential: Credential::new(admission.token, pin),
        endpoint,
        client_id: admission.client_id,
        computer: admission.computer,
        channel,
    })
}

fn refusal(
    status: http::StatusCode,
    reason: &str,
) -> Error {
    if status == http::StatusCode::UNAUTHORIZED {
        return Error::CodeRefused;
    }
    Error::Refused {
        status: status.as_u16(),
        reason: reason.to_owned(),
    }
}

fn admission(response: &Response<Vec<u8>>) -> Result<Admission, Error> {
    let body: serde_json::Value = serde_json::from_slice(response.body()).unwrap_or_default();
    if !response.status().is_success() {
        let reason = body
            .get("error")
            .and_then(serde_json::Value::as_str)
            .unwrap_or("no reason given");
        return Err(refusal(response.status(), reason));
    }
    let field = |name: &'static str| {
        body.get("data")
            .and_then(|data| data.get(name))
            .and_then(serde_json::Value::as_str)
            .filter(|value| !value.trim().is_empty())
            .ok_or(Error::MissingField(name))
    };
    Ok(Admission {
        token: field("token")?.to_owned(),
        client_id: field("clientId")?.to_owned(),
        computer: field("name").ok().and_then(computer_name),
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    fn answer(
        status: u16,
        body: &str,
    ) -> Response<Vec<u8>> {
        let mut response = Response::new(body.as_bytes().to_vec());
        *response.status_mut() = http::StatusCode::from_u16(status).unwrap();
        response
    }

    fn verdict(response: &Response<Vec<u8>>) -> String {
        match admission(response) {
            Ok(Admission {
                token,
                client_id,
                computer,
            }) => format!("paired {token}/{client_id} with {computer:?}"),
            Err(Error::Refused { status, reason }) => format!("refused {status}: {reason}"),
            Err(Error::MissingField(name)) => format!("missing {name}"),
            Err(other) => other.to_string(),
        }
    }

    const CASES: [(u16, &str, &str); 8] = [
        (
            200,
            r#"{"data":{"token":"t","clientId":"c1"}}"#,
            "paired t/c1 with None",
        ),
        (
            200,
            r#"{"data":{"token":"t","clientId":"c1","name":" Studio Mac\n"}}"#,
            "paired t/c1 with Some(\"Studio Mac\")",
        ),
        (
            401,
            r#"{"error":"pairing code is not valid"}"#,
            "the pairing code is used or too old",
        ),
        (
            403,
            r#"{"error":"code expired"}"#,
            "refused 403: code expired",
        ),
        (200, r#"{"data":{"clientId":"c"}}"#, "missing token"),
        (
            200,
            r#"{"data":{"token":" ","clientId":"c"}}"#,
            "missing token",
        ),
        (200, r#"{"data":{"token":"t"}}"#, "missing clientId"),
        (200, "nonsense", "missing token"),
    ];

    #[test]
    fn a_pairing_answer_yields_its_credentials_or_names_what_went_wrong() {
        for (status, body, expected) in CASES {
            assert_eq!(verdict(&answer(status, body)), expected, "{body}");
        }
    }
}

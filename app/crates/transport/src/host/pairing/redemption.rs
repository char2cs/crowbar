mod record;
mod redeemed;
mod unrecorded;

pub(crate) use record::keep;
pub(crate) use redeemed::Redeemed;

use http::{Method, Request, Response, header};

use crate::error::Error;
use crate::host::pairing::greeted::Greeted;
use crate::transport::{Credential, REMOTE_BODY_LIMIT, send};

pub(crate) async fn redeem(
    greeted: Greeted,
    code: &str,
    name: &str,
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
    let body = serde_json::json!({ "code": code, "name": name }).to_string();
    let http_request = Request::builder()
        .method(Method::POST)
        .uri("/v1/pair")
        .header(header::CONTENT_TYPE, "application/json")
        .body(body.into_bytes())
        .map_err(|e| exchange_failed(Error::bad_request(e)))?;
    let response = send(&mut channel, http_request, REMOTE_BODY_LIMIT)
        .await
        .map_err(exchange_failed)?;
    let (token, client_id) = pairing_answer(&response)?;
    Ok(Redeemed {
        credential: Credential::new(token, pin),
        endpoint,
        client_id,
        channel,
    })
}

fn refusal(
    status: http::StatusCode,
    reason: &str,
) -> Error {
    Error::Refused {
        status: status.as_u16(),
        reason: reason.to_owned(),
    }
}

fn pairing_answer(response: &Response<Vec<u8>>) -> Result<(String, String), Error> {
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
            .map(str::to_owned)
            .ok_or(Error::MissingField(name))
    };
    Ok((field("token")?, field("clientId")?))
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
        match pairing_answer(response) {
            Ok((token, client)) => format!("paired {token}/{client}"),
            Err(Error::Refused { status, reason }) => format!("refused {status}: {reason}"),
            Err(Error::MissingField(name)) => format!("missing {name}"),
            Err(other) => panic!("unexpected {other}"),
        }
    }

    const CASES: [(u16, &str, &str); 6] = [
        (
            200,
            r#"{"data":{"token":"t","clientId":"c1"}}"#,
            "paired t/c1",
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

use webview::ProtocolResponse;

pub(crate) const OK: u16 = 200;
pub(crate) const BAD_REQUEST: u16 = 400;
pub(crate) const FORBIDDEN: u16 = 403;
pub(crate) const NOT_FOUND: u16 = 404;
pub(crate) const PAYLOAD_TOO_LARGE: u16 = 413;
pub(crate) const INTERNAL_ERROR: u16 = 500;
pub(crate) const BAD_GATEWAY: u16 = 502;
pub(crate) const GATEWAY_TIMEOUT: u16 = 504;

pub(crate) fn error(
    status: u16,
    message: &str,
) -> ProtocolResponse {
    let body = serde_json::json!({ "error": message })
        .to_string()
        .into_bytes();
    ProtocolResponse {
        status,
        headers: vec![("content-type".into(), "application/json".into())],
        body,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_error_answers_its_status_with_the_message_as_json() {
        let response = error(FORBIDDEN, "not a file dropped here");
        let body: serde_json::Value = serde_json::from_slice(&response.body).unwrap();
        assert_eq!(
            (response.status, response.headers, body),
            (
                FORBIDDEN,
                vec![("content-type".into(), "application/json".into())],
                serde_json::json!({ "error": "not a file dropped here" })
            ),
            "status, json content type, message"
        );
    }
}

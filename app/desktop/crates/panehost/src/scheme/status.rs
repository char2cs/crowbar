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

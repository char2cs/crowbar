use protocol::{
    DaemonRequest, DaemonResponse, Error as TransportError, HostId, HttpMethod, PaneOrigin,
    RelayEndpoint, RequestTarget,
};
use webview::{ProtocolRequest, ProtocolResponse};

use crate::catalog::BundleAsset;
use crate::scheme::status;

pub(crate) const CONTENT_TYPE: &str = "content-type";

pub(crate) fn build_request(
    request: ProtocolRequest,
    origin: &PaneOrigin,
    host: HostId,
    path_and_query: &str,
) -> Option<DaemonRequest> {
    let method = HttpMethod::new(request.method).ok()?;
    let target = RequestTarget::new(path_and_query).ok()?;
    DaemonRequest::new(host, origin.clone(), method, target)
        .with_headers(request.headers)
        .ok()
        .map(|forwarded| forwarded.with_body(request.body))
}

pub(crate) fn relay_response(endpoint: Result<RelayEndpoint, TransportError>) -> ProtocolResponse {
    let body = endpoint
        .map_err(|error| error.to_string())
        .and_then(|endpoint| serde_json::to_vec(&endpoint).map_err(|error| error.to_string()));
    match body {
        Ok(body) => ProtocolResponse {
            status: status::OK,
            headers: vec![(CONTENT_TYPE.into(), "application/json".into())],
            body,
        },
        Err(message) => status::error(status::BAD_GATEWAY, &message),
    }
}

pub(crate) fn bundle_response(asset: Option<BundleAsset>) -> ProtocolResponse {
    match asset {
        Some(asset) => ProtocolResponse {
            status: status::OK,
            headers: vec![
                (CONTENT_TYPE.into(), asset.mime.into()),
                ("cache-control".into(), "no-cache".into()),
            ],
            body: asset.bytes,
        },
        None => status::error(status::NOT_FOUND, "not found"),
    }
}

pub(crate) fn daemon_response(result: Result<DaemonResponse, TransportError>) -> ProtocolResponse {
    match result {
        Ok(response) => ProtocolResponse {
            status: response.status(),
            headers: response.headers().to_vec(),
            body: response.into_body(),
        },
        Err(TransportError::UnknownHost(_)) => status::error(status::NOT_FOUND, "unknown host"),
        Err(TransportError::Denied(reason)) => status::error(status::FORBIDDEN, reason),
        Err(TransportError::Timeout) => status::error(status::GATEWAY_TIMEOUT, "daemon timed out"),
        Err(other) => status::error(status::BAD_GATEWAY, &other.to_string()),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_failure_maps_to_its_http_status() {
        let cases = [
            (
                bundle_response(None),
                status::NOT_FOUND,
                "a missing bundle file",
            ),
            (
                relay_response(Err(TransportError::Timeout)),
                status::BAD_GATEWAY,
                "no relay",
            ),
            (
                daemon_response(Err(TransportError::Timeout)),
                status::GATEWAY_TIMEOUT,
                "a slow daemon",
            ),
        ];
        for (response, status, why) in cases {
            assert_eq!(response.status, status, "{why}");
        }
    }
}

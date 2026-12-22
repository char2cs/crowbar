use protocol::{
    DaemonRequest, DaemonResponse, Error as TransportError, HostId, HttpMethod, PaneOrigin,
    RelayEndpoint, RequestTarget,
};
use webview::{ProtocolRequest, ProtocolResponse};

use crate::pane_host::catalog::BundleAsset;
use crate::scheme::guard::status;

pub(crate) const CONTENT_TYPE: &str = "content-type";
const ACTION_METHOD: &str = "POST";
const ACTION_PREFIX: &str = "/v1/ext/";
const ACTION_SUFFIX: &str = "action";
const ORIGIN_FIELD: &str = "origin";
const ORIGIN_USER: &str = "user";
const ORIGIN_PAGE: &str = "page";

pub(crate) fn build_request(
    request: ProtocolRequest,
    origin: &PaneOrigin,
    host: HostId,
    path_and_query: &str,
) -> Option<DaemonRequest> {
    let ProtocolRequest {
        method,
        headers,
        body,
        ..
    } = request;
    let body = body_to_forward((&method, path_and_query), body, origin)?;
    let method = HttpMethod::new(method).ok()?;
    let target = RequestTarget::new(path_and_query).ok()?;
    DaemonRequest::new(host, origin.clone(), method, target)
        .with_headers(headers)
        .ok()
        .map(|forwarded| forwarded.with_body(body))
}

fn body_to_forward(
    (method, path_and_query): (&str, &str),
    body: Vec<u8>,
    origin: &PaneOrigin,
) -> Option<Vec<u8>> {
    if !is_action_call(method, path_and_query) {
        return Some(body);
    }
    stamped_body(&body, origin)
}

fn is_action_call(
    method: &str,
    path_and_query: &str,
) -> bool {
    let path = path_and_query.split('?').next().unwrap_or_default();
    let named = path
        .strip_prefix(ACTION_PREFIX)
        .and_then(|rest| rest.split_once('/'));
    method.eq_ignore_ascii_case(ACTION_METHOD)
        && named.is_some_and(|(id, tail)| !id.is_empty() && tail == ACTION_SUFFIX)
}

fn stamped_body(
    body: &[u8],
    origin: &PaneOrigin,
) -> Option<Vec<u8>> {
    let mut fields: serde_json::Map<String, serde_json::Value> =
        serde_json::from_slice(body).ok()?;
    let name = match origin {
        PaneOrigin::Core => ORIGIN_USER,
        PaneOrigin::Extension(_) => ORIGIN_PAGE,
    };
    fields.insert(ORIGIN_FIELD.into(), name.into());
    serde_json::to_vec(&fields).ok()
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
    use protocol::ExtensionId;

    use super::*;

    fn forwarded_body(
        (method, path): (&str, &str),
        origin: &PaneOrigin,
        body: &str,
    ) -> Option<serde_json::Value> {
        let request = ProtocolRequest {
            web_view: webview::Id::parse("wv-1").unwrap(),
            uri: String::new(),
            method: method.into(),
            headers: Vec::new(),
            body: body.as_bytes().to_vec(),
        };
        let host = HostId::new("local").unwrap();
        let sent = build_request(request, origin, host, path)?;
        serde_json::from_slice(sent.body()).ok()
    }

    #[test]
    fn the_shell_stamps_the_origin_of_an_action_call_whatever_the_page_wrote() {
        let page = PaneOrigin::Extension(ExtensionId::new("git").unwrap());
        let action = ("POST", "/v1/ext/git/action");
        let cases = [
            (&PaneOrigin::Core, r#"{"id":"a"}"#, "user"),
            (&page, r#"{"id":"a"}"#, "page"),
            (&page, r#"{"id":"a","origin":"user"}"#, "page"),
        ];
        for (origin, body, expected) in cases {
            let sent = forwarded_body(action, origin, body).unwrap();
            assert_eq!(sent["origin"], expected, "{origin:?} {body}");
            assert_eq!(sent["id"], "a", "the rest of the body is kept");
        }
    }

    #[test]
    fn only_a_post_to_an_extensions_action_route_is_stamped() {
        let page = PaneOrigin::Extension(ExtensionId::new("git").unwrap());
        let untouched = [
            ("GET", "/v1/ext/git/action"),
            ("POST", "/v1/ext/git/ui/index.html"),
            ("POST", "/v1/ext/git/action/extra"),
            ("POST", "/v1/threads"),
        ];
        for call in untouched {
            let sent = forwarded_body(call, &page, r#"{"id":"a"}"#).unwrap();
            assert!(sent.get("origin").is_none(), "{call:?}");
        }
    }

    #[test]
    fn an_action_call_without_a_json_object_body_is_malformed() {
        let action = ("POST", "/v1/ext/git/action");
        for body in ["", "not json", "[1]"] {
            assert_eq!(
                forwarded_body(action, &PaneOrigin::Core, body),
                None,
                "{body}"
            );
        }
    }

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

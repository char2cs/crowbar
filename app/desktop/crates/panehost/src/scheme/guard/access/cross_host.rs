use webview::{ProtocolRequest, ProtocolResponse};

use crate::scheme::guard::access::page_caller::PageCaller;

const NO_CONTENT: u16 = 204;
const PREFLIGHT_METHOD: &str = "OPTIONS";
const ALLOWED_METHODS: &str = "GET, POST, PUT, PATCH, DELETE";
const PANE_HEADERS: &str = "content-type, idempotency-key";
const PAGE_ORIGIN: &str = "crowbar://local";
const OPAQUE_ORIGIN: &str = "null";
const ANY_ORIGIN: &str = "*";
const PREFLIGHT_MAX_AGE: &str = "600";
const SHELL_PAGE_GRANTS: [(&str, &str); 3] = [
    ("access-control-allow-origin", PAGE_ORIGIN),
    ("access-control-expose-headers", "*"),
    ("vary", "Origin"),
];
const SANDBOXED_GRANTS: [(&str, &str); 1] = [("access-control-allow-origin", ANY_ORIGIN)];
const GRANTS: [&str; 3] = [
    "access-control-allow-origin",
    "access-control-allow-credentials",
    "access-control-expose-headers",
];

pub(crate) fn caller_of(request: &ProtocolRequest) -> PageCaller {
    match header(&request.headers, "origin") {
        None => PageCaller::Unstated,
        Some(PAGE_ORIGIN) => PageCaller::ShellPage,
        Some(OPAQUE_ORIGIN) => PageCaller::Sandboxed,
        Some(_) => PageCaller::Stranger,
    }
}

pub(crate) fn preflight(request: &ProtocolRequest) -> Option<ProtocolResponse> {
    asked_preflight(&request.method, &request.headers)
}

fn asked_preflight(
    method: &str,
    headers: &[(String, String)],
) -> Option<ProtocolResponse> {
    if !method.eq_ignore_ascii_case(PREFLIGHT_METHOD) {
        return None;
    }
    header(headers, "access-control-request-method")?;
    Some(ProtocolResponse {
        status: NO_CONTENT,
        headers: vec![
            (
                "access-control-allow-methods".into(),
                ALLOWED_METHODS.into(),
            ),
            ("access-control-allow-headers".into(), PANE_HEADERS.into()),
            ("access-control-max-age".into(), PREFLIGHT_MAX_AGE.into()),
        ],
        body: Vec::new(),
    })
}

pub(crate) fn readable_by(
    caller: PageCaller,
    mut response: ProtocolResponse,
) -> ProtocolResponse {
    let granted: &[(&str, &str)] = match caller {
        PageCaller::ShellPage => &SHELL_PAGE_GRANTS,
        PageCaller::Sandboxed => &SANDBOXED_GRANTS,
        PageCaller::Unstated | PageCaller::Stranger => return response,
    };
    response
        .headers
        .retain(|(key, _)| !GRANTS.iter().any(|grant| key.eq_ignore_ascii_case(grant)));
    let granted = granted
        .iter()
        .map(|(key, value)| ((*key).to_owned(), (*value).to_owned()));
    response.headers.extend(granted);
    response
}

fn header<'a>(
    headers: &'a [(String, String)],
    name: &str,
) -> Option<&'a str> {
    headers
        .iter()
        .find(|(key, _)| key.eq_ignore_ascii_case(name))
        .map(|(_, value)| value.as_str())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn preflight(
        method: &str,
        headers: &[(&str, &str)],
    ) -> Option<ProtocolResponse> {
        let headers: Vec<(String, String)> = headers
            .iter()
            .map(|(key, value)| ((*key).to_owned(), (*value).to_owned()))
            .collect();
        asked_preflight(method, &headers)
    }

    fn header_of<'a>(
        response: &'a ProtocolResponse,
        name: &str,
    ) -> Option<&'a str> {
        response
            .headers
            .iter()
            .find(|(key, _)| key.eq_ignore_ascii_case(name))
            .map(|(_, value)| value.as_str())
    }

    #[test]
    fn a_page_reads_what_another_host_answered_it() {
        let answer = ProtocolResponse {
            status: 200,
            headers: vec![("x-crowbar-diff-truncated".into(), "1".into())],
            body: Vec::new(),
        };
        let granted = readable_by(PageCaller::ShellPage, answer.clone());
        assert_eq!(
            header_of(&granted, "access-control-allow-origin"),
            Some(PAGE_ORIGIN)
        );
        assert_eq!(
            header_of(&granted, "access-control-expose-headers"),
            Some("*")
        );
        assert_eq!(header_of(&granted, "vary"), Some("Origin"));
        let sandboxed = readable_by(PageCaller::Sandboxed, answer.clone());
        assert_eq!(
            header_of(&sandboxed, "access-control-allow-origin"),
            Some("*")
        );
        for caller in [PageCaller::Unstated, PageCaller::Stranger] {
            let ungranted = readable_by(caller, answer.clone());
            assert_eq!(header_of(&ungranted, "access-control-allow-origin"), None);
        }
    }

    #[test]
    fn a_preflight_is_answered_for_the_methods_and_headers_panes_send() {
        let asked = [
            ("Origin", PAGE_ORIGIN),
            ("Access-Control-Request-Method", "POST"),
            ("Access-Control-Request-Headers", "content-type"),
        ];
        let answer =
            preflight("OPTIONS", &asked).map(|answer| readable_by(PageCaller::ShellPage, answer));
        let answer = answer.expect("a preflight is answered by the shell");
        assert_eq!(answer.status, 204);
        assert_eq!(
            header_of(&answer, "access-control-allow-origin"),
            Some(PAGE_ORIGIN)
        );
        assert_eq!(
            header_of(&answer, "access-control-allow-headers"),
            Some(PANE_HEADERS)
        );
        assert!(
            header_of(&answer, "access-control-allow-methods").is_some_and(|m| m.contains("POST"))
        );
        assert!(
            preflight("OPTIONS", &[("Origin", PAGE_ORIGIN)]).is_none(),
            "a plain OPTIONS"
        );
        assert!(preflight("GET", &asked).is_none(), "a GET");
    }
}

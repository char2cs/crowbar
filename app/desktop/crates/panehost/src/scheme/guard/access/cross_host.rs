use protocol::PaneOrigin;
use webview::{ProtocolRequest, ProtocolResponse};

use crate::scheme::guard::access::page_caller::PageCaller;
use crate::scheme::guard::assignment::Assignment;

const NO_CONTENT: u16 = 204;
const PREFLIGHT_METHOD: &str = "OPTIONS";
const ALLOWED_METHODS: &str = "GET, POST, PUT, PATCH, DELETE";
const PANE_HEADERS: &str = "content-type, idempotency-key";
const PAGE_ORIGIN: &str = "crowbar://local";
const OPAQUE_ORIGIN: &str = "null";
const ANY_ORIGIN: &str = "*";
const PREFLIGHT_MAX_AGE: &str = "600";
const ALLOW_ORIGIN: &str = "access-control-allow-origin";
const VARY_BY_ORIGIN: (&str, &str) = ("vary", "Origin");
const SHELL_PAGE_GRANTS: [(&str, &str); 3] = [
    (ALLOW_ORIGIN, PAGE_ORIGIN),
    ("access-control-expose-headers", "*"),
    VARY_BY_ORIGIN,
];
const SANDBOXED_GRANTS: [(&str, &str); 1] = [(ALLOW_ORIGIN, ANY_ORIGIN)];
const GRANTS: [&str; 3] = [
    ALLOW_ORIGIN,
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

pub(crate) fn own_page(
    request: &ProtocolRequest,
    (scheme, assignment): (&str, &Assignment),
) -> Option<PageCaller> {
    let PaneOrigin::Extension(_) = assignment.origin else {
        return None;
    };
    let own = format!("{scheme}://{}", assignment.host);
    let is_own = header(&request.headers, "origin") == Some(own.as_str());
    is_own.then_some(PageCaller::OwnPage(own))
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
    caller: &PageCaller,
    mut response: ProtocolResponse,
) -> ProtocolResponse {
    let granted: &[(&str, &str)] = match caller {
        PageCaller::ShellPage => &SHELL_PAGE_GRANTS,
        PageCaller::OwnPage(own) => &[(ALLOW_ORIGIN, own), VARY_BY_ORIGIN],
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
    use protocol::DaemonResponse;
    use sha2::{Digest, Sha256};

    use super::*;
    use crate::test_support::pane_fixture::{Fixture, ask_as, fixture_with, reply};
    use crate::test_support::recorded_extension_bundles;

    const SCRIPT: &[u8] = b"export {};";
    const OWN_SCRIPT: &str = "crowbar://build-box/panes/ext/git/assets/a.js";
    const OWN_ORIGIN: &str = "crowbar://build-box";

    fn paired_page() -> Fixture {
        let f = fixture_with(recorded_extension_bundles());
        let etag = format!("\"{:x}\"", Sha256::digest(SCRIPT));
        let headers = vec![("etag".to_owned(), etag)];
        reply(&f, DaemonResponse::new(200, headers, SCRIPT.to_vec()));
        f
    }

    fn asked_from(origin: &str) -> [(&str, &str); 3] {
        [
            ("Origin", origin),
            ("Access-Control-Request-Method", "GET"),
            ("content-type", "application/json"),
        ]
    }

    #[test]
    fn a_page_of_a_paired_host_loads_the_files_of_its_own_origin() {
        let f = paired_page();
        let asked = asked_from(OWN_ORIGIN);
        let answer = ask_as(&f, f.paired, ("GET", OWN_SCRIPT), &asked);
        assert_eq!((answer.status, answer.body.as_slice()), (200, SCRIPT));
        let ask_first = ask_as(&f, f.paired, ("OPTIONS", OWN_SCRIPT), &asked);
        assert_eq!(ask_first.status, 204);
        for answer in [answer, ask_first] {
            let granted = header_of(&answer, "access-control-allow-origin");
            assert_eq!(granted, Some(OWN_ORIGIN));
            assert_eq!(header_of(&answer, "vary"), Some("Origin"));
            let exposed = header_of(&answer, "access-control-expose-headers");
            assert_eq!(exposed, None, "its own answers need no more");
        }
    }

    #[test]
    fn a_page_of_a_paired_host_gets_nothing_as_another_or_from_elsewhere() {
        const CASES: &[(&str, &str)] = &[
            ("crowbar://laptop", OWN_SCRIPT),
            ("crowbar://build-box.evil", OWN_SCRIPT),
            ("https://build-box", OWN_SCRIPT),
            ("null", OWN_SCRIPT),
            (OWN_ORIGIN, "crowbar://build-box/panes/ext/draw/a.js"),
            (OWN_ORIGIN, "crowbar://laptop/panes/ext/git/assets/a.js"),
            (OWN_ORIGIN, "crowbar://build-box/v1/threads"),
            (OWN_ORIGIN, "crowbar://local/v1/ext/git/action"),
        ];
        let f = paired_page();
        let asks = CASES
            .iter()
            .flat_map(|case| [("GET", case), ("OPTIONS", case)]);
        for (method, (origin, uri)) in asks {
            let answer = ask_as(&f, f.paired, (method, uri), &asked_from(origin));
            assert_eq!(answer.status, 403, "{method} {uri} from {origin}");
        }
        for view in [f.core, f.ext] {
            let answer = ask_as(&f, view, ("GET", OWN_SCRIPT), &asked_from(OWN_ORIGIN));
            let granted = header_of(&answer, "access-control-allow-origin");
            assert_eq!((answer.status, granted), (403, None), "a page of this host");
        }
        assert!(f.transport.seen.lock().unwrap().is_empty());
    }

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
        let granted = readable_by(&PageCaller::ShellPage, answer.clone());
        assert_eq!(
            header_of(&granted, "access-control-allow-origin"),
            Some(PAGE_ORIGIN)
        );
        assert_eq!(
            header_of(&granted, "access-control-expose-headers"),
            Some("*")
        );
        assert_eq!(header_of(&granted, "vary"), Some("Origin"));
        let sandboxed = readable_by(&PageCaller::Sandboxed, answer.clone());
        assert_eq!(
            header_of(&sandboxed, "access-control-allow-origin"),
            Some("*")
        );
        for caller in &[PageCaller::Unstated, PageCaller::Stranger] {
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
            preflight("OPTIONS", &asked).map(|answer| readable_by(&PageCaller::ShellPage, answer));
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

use tauri::http;

use bundle::Bundle;
pub(crate) use verdict::Verdict;

mod bundle;
mod verdict;

const OPAQUE_ORIGIN: &str = "null";
const SENDING_METHOD: &str = "POST";
const ACCEPTED_TYPES: [&str; 2] = ["application/json", "application/yaml"];

type Request = http::Request<Vec<u8>>;

pub(crate) fn screen(request: &mut Request) -> (Verdict, Option<http::HeaderValue>) {
    let policy = Bundle::of(request.uri()).map(|bundle| bundle.policy());
    let verdict = verdict(request);
    if matches!(verdict, Verdict::Frame) {
        request.headers_mut().remove(http::header::ORIGIN);
    }
    (verdict, policy)
}

fn verdict(request: &Request) -> Verdict {
    let opaque = is_from_opaque_origin(request.headers());
    let page = page_origin(request.headers());
    if is_unaccepted_post(request) {
        return Verdict::Refused(page);
    }
    if !opaque {
        return Verdict::Page(page);
    }
    let reads_a_file = request.method() == http::Method::GET
        && Bundle::of(request.uri()).is_some_and(|bundle| bundle.names_a_plain_file());
    if reads_a_file {
        return Verdict::Frame;
    }
    Verdict::Refused(page)
}

fn is_unaccepted_post(request: &Request) -> bool {
    if !request
        .method()
        .as_str()
        .eq_ignore_ascii_case(SENDING_METHOD)
    {
        return false;
    }
    let mut types = request
        .headers()
        .get_all(http::header::CONTENT_TYPE)
        .iter()
        .peekable();
    types.peek().is_none() || !types.all(is_accepted)
}

fn is_accepted(content_type: &http::HeaderValue) -> bool {
    content_type.to_str().is_ok_and(|text| {
        let media_type = text.split(';').next().unwrap_or_default().trim();
        ACCEPTED_TYPES
            .iter()
            .any(|accepted| media_type.eq_ignore_ascii_case(accepted))
    })
}

fn is_from_opaque_origin(headers: &http::HeaderMap) -> bool {
    headers
        .get_all(http::header::ORIGIN)
        .iter()
        .any(|origin| origin.as_bytes() == OPAQUE_ORIGIN.as_bytes())
}

fn page_origin(headers: &http::HeaderMap) -> Option<http::HeaderValue> {
    if is_from_opaque_origin(headers) {
        return None;
    }
    headers.get(http::header::ORIGIN).cloned()
}

#[cfg(test)]
mod tests {
    use super::*;

    const PAGE: &str = "tauri://localhost";
    const JSON: &str = "application/json";

    #[derive(Debug, Clone, Copy, PartialEq, Eq)]
    enum Outcome {
        Passed,
        Refused,
    }

    type Case = (
        &'static str,
        (&'static str, &'static str),
        (Option<&'static str>, Option<&'static str>),
        Outcome,
    );

    const SPACES: &str = "/v1/spaces";
    const FILE: &str = "/v1/ext/git/ui/block.js";

    const CASES: &[Case] = &[
        (
            "frame post",
            ("POST", SPACES),
            (Some("null"), Some(JSON)),
            Outcome::Refused,
        ),
        (
            "frame read",
            ("GET", SPACES),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "frame preflight",
            ("OPTIONS", SPACES),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "frame bundle preflight",
            ("OPTIONS", FILE),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "frame bundle",
            ("GET", FILE),
            (Some("null"), None),
            Outcome::Passed,
        ),
        (
            "frame bundle head",
            ("HEAD", FILE),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "frame bundle write",
            ("PUT", FILE),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "frame bundle post",
            ("POST", FILE),
            (Some("null"), Some(JSON)),
            Outcome::Refused,
        ),
        (
            "frame folder",
            ("GET", "/v1/ext/git/ui/"),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "frame status",
            ("GET", "/v1/ext/git/status"),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "frame action",
            ("GET", "/v1/ext/git/action"),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "frame bad id",
            ("GET", "/v1/ext/Git/ui/a"),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "frame no id",
            ("GET", "/v1/ext//ui/a"),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "dots",
            ("GET", "/v1/ext/git/ui/../x"),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "coded dots",
            ("GET", "/v1/ext/git/ui/%2E%2e/x"),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "coded slash",
            ("GET", "/v1/ext/git/ui/a%2Fb"),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "coded backslash",
            ("GET", "/v1/ext/git/ui/a%5cb"),
            (Some("null"), None),
            Outcome::Refused,
        ),
        (
            "untyped post",
            ("POST", SPACES),
            (None, None),
            Outcome::Refused,
        ),
        (
            "text post",
            ("POST", SPACES),
            (None, Some("text/plain")),
            Outcome::Refused,
        ),
        (
            "urlencoded post",
            ("POST", SPACES),
            (None, Some("application/x-www-form-urlencoded")),
            Outcome::Refused,
        ),
        (
            "multipart post",
            ("POST", SPACES),
            (Some(PAGE), Some("multipart/form-data; boundary=b")),
            Outcome::Refused,
        ),
        (
            "lookalike type",
            ("POST", SPACES),
            (None, Some("application/json-seq")),
            Outcome::Refused,
        ),
        (
            "any case method",
            ("pOsT", SPACES),
            (None, None),
            Outcome::Refused,
        ),
        (
            "JSON post",
            ("POST", SPACES),
            (Some(PAGE), Some(JSON)),
            Outcome::Passed,
        ),
        (
            "JSON with charset",
            ("POST", SPACES),
            (None, Some(" Application/JSON ; charset=utf-8")),
            Outcome::Passed,
        ),
        (
            "YAML post",
            ("POST", SPACES),
            (Some(PAGE), Some("application/yaml")),
            Outcome::Passed,
        ),
        (
            "page preflight",
            ("OPTIONS", SPACES),
            (Some(PAGE), None),
            Outcome::Passed,
        ),
        (
            "page read",
            ("GET", SPACES),
            (Some(PAGE), None),
            Outcome::Passed,
        ),
        (
            "unnamed read",
            ("GET", SPACES),
            (None, None),
            Outcome::Passed,
        ),
        (
            "unnamed upload",
            ("PUT", SPACES),
            (None, Some("text/plain")),
            Outcome::Passed,
        ),
    ];

    fn request(
        (method, path): (&str, &str),
        (origin, content_type): (Option<&str>, Option<&str>),
    ) -> Request {
        let mut builder = http::Request::builder()
            .method(method)
            .uri(format!("crowbar://host-1{path}"));
        if let Some(origin) = origin {
            builder = builder.header(http::header::ORIGIN, origin);
        }
        if let Some(content_type) = content_type {
            builder = builder.header(http::header::CONTENT_TYPE, content_type);
        }
        builder.body(Vec::new()).unwrap()
    }

    fn outcome(mut request: Request) -> Outcome {
        match screen(&mut request).0 {
            Verdict::Refused(_) => Outcome::Refused,
            Verdict::Page(_) | Verdict::Frame => Outcome::Passed,
        }
    }

    #[test]
    fn each_request_is_passed_on_or_refused() {
        let failed: Vec<&str> = CASES
            .iter()
            .filter(|(_, line, headers, expected)| outcome(request(*line, *headers)) != *expected)
            .map(|(name, ..)| *name)
            .collect();
        assert!(failed.is_empty(), "failed cases: {failed:?}");
    }

    #[test]
    fn a_post_with_any_unaccepted_type_among_several_is_refused() {
        let mut sent = request(("POST", SPACES), (None, Some(JSON)));
        sent.headers_mut().append(
            http::header::CONTENT_TYPE,
            http::HeaderValue::from_static("text/plain"),
        );

        assert_eq!(outcome(sent), Outcome::Refused);
    }

    #[test]
    fn only_a_frames_bundle_read_loses_its_origin() {
        const CASES: &[(&str, Option<&str>)] = &[(FILE, None), (SPACES, Some("null"))];
        for (path, kept) in CASES {
            let mut sent = request(("GET", path), (Some("null"), None));

            screen(&mut sent);

            let origin = sent.headers().get(http::header::ORIGIN);
            assert_eq!(origin.map(|value| value.to_str().unwrap()), *kept, "{path}");
        }
    }

    #[test]
    fn the_apps_origin_is_kept_for_the_answer_and_an_opaque_one_is_not() {
        let page = http::HeaderValue::from_static(PAGE);
        let cases = [(PAGE, Some(page)), ("null", None)];
        for (origin, kept) in cases {
            let mut sent = request(("POST", SPACES), (Some(origin), None));

            assert_eq!(screen(&mut sent).0, Verdict::Refused(kept), "{origin}");
        }
    }
}

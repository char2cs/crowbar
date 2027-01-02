use protocol::PaneOrigin;
use webview::ProtocolResponse;

use crate::scheme::guard::status;
use crate::scheme::protocol::forwarding::CONTENT_TYPE;
use crate::scheme::protocol::route::Route;

const PAGE: &str = ".html";
const HTML: &str = "text/html; charset=utf-8";
const WORDS: &str = "{words}";
const FAILED: &str = "This page couldn\u{2019}t be loaded.";
const WAITS: &str =
    "This page couldn\u{2019}t be loaded. It loads by itself when the computer is back.";
const LAYOUT: &str = include_str!("page_words.html");

pub(crate) fn is_page(route: &Route) -> bool {
    match route {
        Route::CoreBundle { path } | Route::ExtensionBundle { path, .. } => path.ends_with(PAGE),
        _ => false,
    }
}

pub(crate) fn in_words(
    mut answer: ProtocolResponse,
    origin: Option<&PaneOrigin>,
) -> ProtocolResponse {
    if answer.status == status::OK {
        return answer;
    }
    let words = words_for(answer.status, origin);
    let is_type = |name: &str| name.eq_ignore_ascii_case(CONTENT_TYPE);
    answer.headers.retain(|(name, _)| !is_type(name));
    answer.headers.push((CONTENT_TYPE.into(), HTML.into()));
    answer.body = LAYOUT.replace(WORDS, words).into_bytes();
    answer
}

fn words_for(
    code: u16,
    origin: Option<&PaneOrigin>,
) -> &'static str {
    match origin {
        Some(PaneOrigin::Extension(_)) if code >= status::BAD_GATEWAY => WAITS,
        _ => FAILED,
    }
}

#[cfg(test)]
mod tests {
    use protocol::{DaemonResponse, Error};

    use super::*;
    use crate::scheme::guard::csp;
    use crate::test_support::pane_fixture::{ask, fixture_with, header_of, reply};
    use crate::test_support::recorded_extension_bundles;

    const CASES: [(&str, bool, bool); 3] = [
        ("display: grid", false, true),
        ("place-content: center", false, true),
        ("font:", true, false),
    ];

    const GIT: &str = "crowbar://build-box/panes/ext/git/";

    fn shown(answer: &ProtocolResponse) -> String {
        assert_eq!(header_of(answer, CONTENT_TYPE), Some(HTML));
        String::from_utf8(answer.body.clone()).unwrap()
    }

    #[test]
    fn a_page_of_a_computer_that_is_away_says_that_it_loads_later() {
        let away = [
            Ok(DaemonResponse::new(503, Vec::new(), Vec::new())),
            Err(Error::Timeout),
        ];
        for answer in away {
            let f = fixture_with(recorded_extension_bundles());
            *f.transport.answer.lock().unwrap() = Some(answer);
            let answer = ask(&f, f.paired, &format!("{GIT}changes.html"));
            assert!(answer.status >= status::BAD_GATEWAY);
            assert!(shown(&answer).contains(WAITS));
            assert!(header_of(&answer, csp::HEADER).is_some());
        }
    }

    #[test]
    fn only_on_the_phone_the_words_stand_in_the_middle_of_the_page() {
        let (everywhere, phone) = LAYOUT
            .split_once("@supports (-webkit-touch-callout: none)")
            .expect("the phone has rules of its own");
        for (rule, is_everywhere, is_of_the_phone) in CASES {
            assert_eq!(everywhere.contains(rule), is_everywhere, "{rule}");
            assert_eq!(phone.contains(rule), is_of_the_phone, "{rule}");
        }
    }

    #[test]
    fn a_page_that_is_not_there_promises_nothing_and_a_file_is_no_page() {
        let f = fixture_with(recorded_extension_bundles());
        reply(&f, DaemonResponse::new(404, Vec::new(), Vec::new()));
        let missing = ask(&f, f.paired, &format!("{GIT}gone.html"));
        assert_eq!(missing.status, status::NOT_FOUND);
        assert!(shown(&missing).contains(FAILED) && !shown(&missing).contains(WAITS));
        let refused = ask(&f, f.ext, "crowbar://local/panes/core/chat/index.html");
        assert!(shown(&refused).contains(FAILED));
        let script = ask(&f, f.paired, &format!("{GIT}changes.js"));
        assert_eq!(header_of(&script, CONTENT_TYPE), Some("application/json"));
    }
}

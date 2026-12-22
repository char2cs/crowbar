use protocol::{ExtensionId, HostId, PaneOrigin};
use webview::ProtocolRequest;

use crate::scheme::guard::assignment::Assignment;
use crate::scheme::protocol::route::Route;

const ASK_TYPE: &str = "application/json";
const SENDING_METHOD: &str = "POST";
const READING_METHOD: &str = "GET";
const ACCEPTED_TYPES: [&str; 2] = [ASK_TYPE, "application/yaml"];

pub(crate) fn admits(
    assignment: &Assignment,
    request: &ProtocolRequest,
    route: &Route,
) -> bool {
    allows(assignment, route)
        && names_a_body_type(request, route)
        && (!is_framed_bundle(assignment, route) || is_read(&request.method))
}

pub(crate) fn frame_loads(
    assignment: &Assignment,
    method: &str,
    route: &Route,
) -> bool {
    is_framed_bundle(assignment, route) && is_read(method) && allows(assignment, route)
}

fn is_framed_bundle(
    assignment: &Assignment,
    route: &Route,
) -> bool {
    matches!(assignment.origin, PaneOrigin::Core) && matches!(route, Route::ExtensionBundle { .. })
}

fn is_read(method: &str) -> bool {
    method.eq_ignore_ascii_case(READING_METHOD)
}

fn allows(
    assignment: &Assignment,
    route: &Route,
) -> bool {
    match (&assignment.origin, route) {
        (PaneOrigin::Core, Route::ExtensionBundle { host, path, .. }) => {
            *host == assignment.host && is_plain(path)
        },
        (PaneOrigin::Core, _) => true,
        (PaneOrigin::Extension(own), route) => extension_allows(own, &assignment.host, route),
    }
}

fn extension_allows(
    own: &ExtensionId,
    host: &HostId,
    route: &Route,
) -> bool {
    match route {
        Route::Relay { host: asked } => asked == host,
        Route::Menu => true,
        Route::ExtensionBundle {
            host: asked,
            extension,
            path,
        } => asked == host && extension == own && is_plain(path),
        Route::Daemon {
            host: asked,
            path_and_query,
        } => asked == host && is_own_call(own, path_and_query),
        Route::CoreBundle { .. } | Route::DroppedFile => false,
    }
}

fn is_own_call(
    own: &ExtensionId,
    path_and_query: &str,
) -> bool {
    is_plain(path_and_query) && path_and_query.starts_with(&format!("/v1/ext/{own}/"))
}

fn names_a_body_type(
    request: &ProtocolRequest,
    route: &Route,
) -> bool {
    let sent = content_type(request);
    if matches!(route, Route::Menu | Route::DroppedFile) {
        return sent == Some(ASK_TYPE);
    }
    !request.method.eq_ignore_ascii_case(SENDING_METHOD) || sent.is_some_and(is_accepted)
}

fn content_type(request: &ProtocolRequest) -> Option<&str> {
    request
        .headers
        .iter()
        .find(|(key, _)| key.eq_ignore_ascii_case("content-type"))
        .map(|(_, value)| value.as_str())
}

fn is_accepted(content_type: &str) -> bool {
    let media_type = content_type.split(';').next().unwrap_or_default().trim();
    ACCEPTED_TYPES
        .iter()
        .any(|accepted| media_type.eq_ignore_ascii_case(accepted))
}

const TRAVERSAL_MARKERS: [&str; 5] = ["..", "%2e", "%2f", "%5c", "\\"];

fn is_plain(path_and_query: &str) -> bool {
    let lowered = path_and_query.to_ascii_lowercase();
    TRAVERSAL_MARKERS
        .iter()
        .all(|marker| !lowered.contains(marker))
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    type Case = (&'static str, Assignment, Route, bool);

    fn assigned(
        origin: PaneOrigin,
        host: &str,
    ) -> Assignment {
        Assignment {
            pane: PaneId::new("p1").unwrap(),
            origin,
            host: HostId::new(host).unwrap(),
        }
    }

    fn core() -> Assignment {
        assigned(PaneOrigin::Core, "local")
    }

    fn on_host(
        host: &str,
        name: &str,
    ) -> Assignment {
        assigned(PaneOrigin::Extension(ExtensionId::new(name).unwrap()), host)
    }

    fn extension(name: &str) -> Assignment {
        on_host("local", name)
    }

    fn daemon_on(
        host: &str,
        path: &str,
    ) -> Route {
        Route::Daemon {
            host: HostId::new(host).unwrap(),
            path_and_query: path.into(),
        }
    }

    fn daemon(path: &str) -> Route {
        daemon_on("local", path)
    }

    fn bundle_on(
        host: &str,
        (name, path): (&str, &str),
    ) -> Route {
        Route::ExtensionBundle {
            host: HostId::new(host).unwrap(),
            extension: ExtensionId::new(name).unwrap(),
            path: path.into(),
        }
    }

    fn bundle(name: &str) -> Route {
        bundle_on("local", (name, "a"))
    }

    fn core_bundle() -> Route {
        Route::CoreBundle {
            path: String::new(),
        }
    }

    fn relay_on(host: &str) -> Route {
        Route::Relay {
            host: HostId::new(host).unwrap(),
        }
    }

    fn core_cases() -> Vec<Case> {
        vec![
            ("core reaches the core bundle", core(), core_bundle(), true),
            (
                "core reaches the whole daemon",
                core(),
                daemon("/v1/threads"),
                true,
            ),
            (
                "core reaches any paired host",
                core(),
                daemon_on("build-box", "/v1/ext/git/action"),
                true,
            ),
            (
                "core may ask for its relay",
                core(),
                relay_on("local"),
                true,
            ),
            ("core may ask for a menu", core(), Route::Menu, true),
            (
                "core may read a dropped file",
                core(),
                Route::DroppedFile,
                true,
            ),
        ]
    }

    fn block_renderer_cases() -> Vec<Case> {
        vec![
            (
                "core reads an extension bundle of its host for a block renderer",
                core(),
                bundle("git"),
                true,
            ),
            (
                "core cannot read an extension bundle of another host",
                core(),
                bundle_on("build-box", ("git", "a")),
                false,
            ),
            (
                "core cannot climb out of an extension bundle",
                core(),
                bundle_on("local", ("git", "../draw/a")),
                false,
            ),
        ]
    }

    fn extension_bundle_cases() -> Vec<Case> {
        vec![
            (
                "extension reaches its own bundle",
                extension("git"),
                bundle("git"),
                true,
            ),
            (
                "extension cannot read a foreign bundle",
                extension("git"),
                bundle("draw"),
                false,
            ),
            (
                "extension cannot read the core bundle",
                extension("git"),
                core_bundle(),
                false,
            ),
            (
                "extension cannot climb out of its bundle",
                extension("git"),
                bundle_on("local", ("git", "../draw/index.html")),
                false,
            ),
            (
                "extension cannot climb out of its bundle with encoded dots",
                extension("git"),
                bundle_on("local", ("git", "%2e%2e/draw/index.html")),
                false,
            ),
            (
                "extension cannot read a bundle of another host",
                extension("git"),
                bundle_on("build-box", ("git", "a")),
                false,
            ),
        ]
    }

    fn extension_route_cases() -> Vec<Case> {
        vec![
            (
                "extension reaches its own routes",
                extension("git"),
                daemon("/v1/ext/git/action"),
                true,
            ),
            (
                "extension reaches its own routes with a query",
                extension("git"),
                daemon("/v1/ext/git/ui/index.html?x=1"),
                true,
            ),
        ]
    }

    fn extension_refused_cases() -> Vec<Case> {
        vec![
            (
                "extension cannot reach a thread route",
                extension("git"),
                daemon("/v1/threads/t1/files"),
                false,
            ),
            (
                "extension cannot use a prefix lookalike",
                extension("git"),
                daemon("/v1/ext/gitx/x"),
                false,
            ),
            (
                "extension cannot reach foreign routes",
                extension("git"),
                daemon("/v1/ext/draw/x"),
                false,
            ),
            (
                "extension cannot reach the general api",
                extension("git"),
                daemon("/v1/threads"),
                false,
            ),
            (
                "extension cannot reach the engine hello",
                extension("git"),
                daemon("/v1/hello"),
                false,
            ),
            (
                "extension cannot read a dropped file",
                extension("git"),
                Route::DroppedFile,
                false,
            ),
        ]
    }

    fn escape_cases() -> Vec<Case> {
        vec![
            (
                "extension cannot climb with dots",
                extension("git"),
                daemon("/v1/ext/git/../other/x"),
                false,
            ),
            (
                "extension cannot climb with encoded dots",
                extension("git"),
                daemon("/v1/ext/git/%2e%2e/x"),
                false,
            ),
            (
                "extension cannot climb with upper-case encoding",
                extension("git"),
                daemon("/v1/ext/git/%2E%2E/x"),
                false,
            ),
            (
                "extension cannot smuggle an encoded slash",
                extension("git"),
                daemon("/v1/ext/git/a%2fb"),
                false,
            ),
            (
                "extension cannot smuggle a backslash",
                extension("git"),
                daemon("/v1/ext/git/a\\b"),
                false,
            ),
        ]
    }

    fn host_cases() -> Vec<Case> {
        vec![
            (
                "a page reaches its own host",
                on_host("laptop", "git"),
                daemon_on("laptop", "/v1/ext/git/action"),
                true,
            ),
            (
                "a page of host A cannot call host B",
                on_host("laptop", "git"),
                daemon_on("build-box", "/v1/ext/git/action"),
                false,
            ),
            (
                "a page of host A cannot ask host B for a relay",
                on_host("laptop", "git"),
                relay_on("build-box"),
                false,
            ),
            (
                "a page asks for the relay of its own host",
                on_host("laptop", "git"),
                relay_on("laptop"),
                true,
            ),
            (
                "a page may ask for a menu",
                on_host("laptop", "git"),
                Route::Menu,
                true,
            ),
        ]
    }

    fn cases() -> Vec<Case> {
        [
            core_cases(),
            block_renderer_cases(),
            extension_bundle_cases(),
            extension_route_cases(),
            extension_refused_cases(),
            escape_cases(),
            host_cases(),
        ]
        .concat()
    }

    type Asked = (
        &'static str,
        (&'static str, fn() -> Route),
        Option<&'static str>,
        bool,
    );

    fn threads() -> Route {
        daemon("/v1/threads")
    }

    fn menu() -> Route {
        Route::Menu
    }

    fn dropped_file() -> Route {
        Route::DroppedFile
    }

    const CASES: &[Asked] = &[
        ("no type", ("POST", threads), None, false),
        ("plain text", ("POST", threads), Some("text/plain"), false),
        (
            "a urlencoded form",
            ("POST", threads),
            Some("application/x-www-form-urlencoded"),
            false,
        ),
        (
            "a multipart form",
            ("POST", threads),
            Some("multipart/form-data; boundary=b"),
            false,
        ),
        (
            "a lookalike type",
            ("POST", threads),
            Some("application/json-seq"),
            false,
        ),
        ("JSON", ("POST", threads), Some("application/json"), true),
        ("YAML", ("POST", threads), Some("application/yaml"), true),
        (
            "JSON with a charset",
            ("POST", threads),
            Some(" Application/JSON ; charset=utf-8"),
            true,
        ),
        ("any case of the method", ("pOsT", threads), None, false),
        ("the core bundle", ("POST", core_bundle), None, false),
        ("a read", ("GET", threads), None, true),
        ("a preflight", ("OPTIONS", threads), None, true),
        ("an upload", ("PUT", threads), Some("text/plain"), true),
        ("a menu", ("POST", menu), Some("application/json"), true),
        (
            "a menu in YAML",
            ("POST", menu),
            Some("application/yaml"),
            false,
        ),
        (
            "a menu with parameters",
            ("POST", menu),
            Some("application/json; charset=utf-8"),
            false,
        ),
        ("an untyped menu read", ("GET", menu), None, false),
        (
            "a dropped file",
            ("POST", dropped_file),
            Some("application/json"),
            true,
        ),
        (
            "an untyped dropped file",
            ("POST", dropped_file),
            None,
            false,
        ),
    ];

    fn sent(
        method: &str,
        content_type: Option<&str>,
    ) -> ProtocolRequest {
        ProtocolRequest {
            web_view: crate::test_support::view_ids(1)[0],
            uri: String::new(),
            method: method.into(),
            headers: content_type
                .map(|value| ("Content-Type".to_owned(), value.to_owned()))
                .into_iter()
                .collect(),
            body: Vec::new(),
        }
    }

    #[test]
    fn a_post_is_accepted_only_in_a_named_body_type() {
        let failed: Vec<&str> = CASES
            .iter()
            .filter(|(_, (method, route), content_type, expected)| {
                names_a_body_type(&sent(method, *content_type), &route()) != *expected
            })
            .map(|(name, ..)| *name)
            .collect();
        assert!(failed.is_empty(), "failed cases: {failed:?}");
    }

    type Load = (
        &'static str,
        (fn() -> Assignment, &'static str, fn() -> Route),
        bool,
    );

    fn git_page() -> Assignment {
        extension("git")
    }

    fn git_bundle() -> Route {
        bundle("git")
    }

    fn relay() -> Route {
        relay_on("local")
    }

    const LOADS: &[Load] = &[
        ("its block renderer", (core, "GET", git_bundle), true),
        ("any case of the method", (core, "get", git_bundle), true),
        ("a write to a bundle", (core, "POST", git_bundle), false),
        ("a bundle preflight", (core, "OPTIONS", git_bundle), false),
        ("the daemon", (core, "GET", threads), false),
        ("the core bundle", (core, "GET", core_bundle), false),
        ("the relay", (core, "GET", relay), false),
        ("a menu", (core, "GET", menu), false),
        ("a dropped file", (core, "GET", dropped_file), false),
        (
            "an extension page's frame",
            (git_page, "GET", git_bundle),
            false,
        ),
    ];

    #[test]
    fn a_sandboxed_frame_of_the_core_page_reads_only_an_extension_bundle() {
        let failed: Vec<&str> = LOADS
            .iter()
            .filter(|(_, (assignment, method, route), expected)| {
                frame_loads(&assignment(), method, &route()) != *expected
            })
            .map(|(name, ..)| *name)
            .collect();
        assert!(failed.is_empty(), "failed cases: {failed:?}");
    }

    #[test]
    fn every_origin_reaches_exactly_what_it_owns() {
        let failed: Vec<&str> = cases()
            .iter()
            .filter(|(_, assignment, route, expected)| allows(assignment, route) != *expected)
            .map(|(name, ..)| *name)
            .collect();
        assert!(failed.is_empty(), "failed cases: {failed:?}");
    }
}

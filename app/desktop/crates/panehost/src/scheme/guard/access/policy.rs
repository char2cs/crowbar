use protocol::{ExtensionId, HostId, PaneOrigin};
use webview::ProtocolRequest;

use crate::scheme::guard::assignment::Assignment;
use crate::scheme::protocol::route::Route;

const ASK_TYPE: &str = "application/json";

pub(crate) fn frame_loads(
    assignment: &Assignment,
    route: &Route,
) -> bool {
    matches!(assignment.origin, PaneOrigin::Core)
        && matches!(route, Route::ExtensionBundle { .. })
        && allows(assignment, route)
}

pub(crate) fn allows(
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

pub(crate) fn asks_with_json(
    request: &ProtocolRequest,
    route: &Route,
) -> bool {
    !matches!(route, Route::Menu | Route::DroppedFile)
        || request
            .headers
            .iter()
            .any(|(key, value)| key.eq_ignore_ascii_case("content-type") && value == ASK_TYPE)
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
            extension_bundle_cases(),
            block_renderer_cases(),
            extension_route_cases(),
            extension_refused_cases(),
            escape_cases(),
            host_cases(),
        ]
        .concat()
    }

    #[test]
    fn a_sandboxed_frame_of_the_core_page_reads_only_an_extension_bundle() {
        let cases = [
            ("its block renderer", core(), bundle("git"), true),
            ("the daemon", core(), daemon("/v1/projects"), false),
            ("the core bundle", core(), core_bundle(), false),
            ("the relay", core(), relay_on("local"), false),
            (
                "an extension page's frame",
                extension("git"),
                bundle("git"),
                false,
            ),
        ];
        for (name, assignment, route, expected) in cases {
            assert_eq!(frame_loads(&assignment, &route), expected, "{name}");
        }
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

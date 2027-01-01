use std::sync::Arc;

use protocol::{DaemonRequest, DaemonTransport, ExtensionId, HostId, PaneOrigin, RelayScope};
use webview::{ProtocolHandler, ProtocolRequest, ProtocolResponder};

use crate::catalog::PaneBundles;
use crate::scheme::dropped::dropped_files::DroppedFiles;
use crate::scheme::dropped::dropped_route;
use crate::scheme::guard::access::authorized::Authorized;
use crate::scheme::guard::access::cross_host;
use crate::scheme::guard::access::page_caller::PageCaller;
use crate::scheme::guard::access::policy::{admits, frame_loads};
use crate::scheme::guard::csp;
use crate::scheme::guard::origin_table::OriginTable;
use crate::scheme::guard::status;
use crate::scheme::menu::menu_route;
use crate::scheme::menu::pane_menus::PaneMenus;
use crate::scheme::protocol::forwarding::{
    build_request, bundle_response, daemon_response, relay_response,
};
use crate::scheme::protocol::page_words;
use crate::scheme::protocol::pane_tables::PaneTables;
use crate::scheme::protocol::route::{Route, parse};

pub struct PaneProtocol {
    scheme: String,
    transport: Arc<dyn DaemonTransport>,
    bundles: PaneBundles,
    origins: OriginTable,
    menus: PaneMenus,
    dropped: DroppedFiles,
}

impl std::fmt::Debug for PaneProtocol {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("PaneProtocol")
            .field("scheme", &self.scheme)
            .finish_non_exhaustive()
    }
}

impl PaneProtocol {
    #[must_use]
    pub fn new(
        scheme: impl Into<String>,
        transport: Arc<dyn DaemonTransport>,
        bundles: PaneBundles,
        tables: PaneTables,
    ) -> Self {
        Self {
            scheme: scheme.into(),
            transport,
            bundles,
            origins: tables.origins,
            menus: tables.menus,
            dropped: tables.dropped,
        }
    }

    fn serve(
        &self,
        call: Authorized,
        respond: ProtocolResponder,
    ) {
        let Authorized {
            request,
            assignment,
            route,
        } = call;
        match route {
            Route::CoreBundle { path } => respond(bundle_response(self.bundles.core.read(&path))),
            Route::ExtensionBundle {
                host,
                extension,
                path,
            } => self.extension_bundle(((host, extension), path), &assignment.origin, respond),
            Route::Relay { host } => {
                self.relay(
                    RelayScope::new(host, assignment.pane, assignment.origin),
                    respond,
                );
            },
            Route::Menu => menu_route::ask(&self.menus, (assignment, request), respond),
            Route::DroppedFile => {
                dropped_route::read(&self.dropped, (assignment.pane, request), respond);
            },
            Route::Daemon {
                host,
                path_and_query,
            } => {
                self.forward(
                    build_request(request, &assignment.origin, host, &path_and_query),
                    respond,
                );
            },
        }
    }
}

impl PaneProtocol {
    fn extension_bundle(
        &self,
        (owner, path): ((HostId, ExtensionId), String),
        origin: &PaneOrigin,
        respond: ProtocolResponder,
    ) {
        let policy = csp::bundle_policy(&self.scheme, origin, (&owner.0, &owner.1));
        self.bundles.extensions.read(
            &self.transport,
            (owner, path),
            Box::new(move |fetched| {
                let answer =
                    fetched.map_or_else(|error| daemon_response(Err(error)), bundle_response);
                respond(csp::secured(answer, policy));
            }),
        );
    }

    fn relay(
        &self,
        scope: RelayScope,
        respond: ProtocolResponder,
    ) {
        let transport = Arc::clone(&self.transport);
        let spawned = std::thread::Builder::new()
            .name("crowbar-relay".into())
            .spawn(move || respond(relay_response(transport.relay_endpoint(&scope))));
        if let Err(error) = spawned {
            tracing::error!(%error, "could not start the relay lookup");
        }
    }

    fn forward(
        &self,
        request: Option<DaemonRequest>,
        respond: ProtocolResponder,
    ) {
        match request {
            Some(forwarded) => self.transport.request(
                forwarded,
                Box::new(move |result| respond(daemon_response(result))),
            ),
            None => respond(status::error(status::BAD_REQUEST, "malformed request")),
        }
    }
}

impl PaneProtocol {
    fn readable(
        &self,
        request: &ProtocolRequest,
        respond: ProtocolResponder,
    ) -> ProtocolResponder {
        let route = parse(&self.scheme, &request.uri);
        if !route.as_ref().is_some_and(page_words::is_page) {
            return respond;
        }
        let page = self.origins.get(request.web_view);
        Box::new(move |answer| {
            let origin = page.as_ref().map(|page| &page.origin);
            respond(page_words::in_words(answer, origin));
        })
    }

    fn caller_of(
        &self,
        request: &ProtocolRequest,
    ) -> PageCaller {
        match cross_host::caller_of(request) {
            PageCaller::Sandboxed if !self.loads_a_frame(request) => PageCaller::Stranger,
            PageCaller::Stranger => self
                .origins
                .get(request.web_view)
                .and_then(|page| cross_host::own_page(request, (&self.scheme, &page)))
                .unwrap_or(PageCaller::Stranger),
            caller => caller,
        }
    }

    fn loads_a_frame(
        &self,
        request: &ProtocolRequest,
    ) -> bool {
        let assignment = self.origins.get(request.web_view);
        let route = parse(&self.scheme, &request.uri);
        assignment
            .zip(route)
            .is_some_and(|(assignment, route)| frame_loads(&assignment, &request.method, &route))
    }
}

impl ProtocolHandler for PaneProtocol {
    fn handle(
        &self,
        request: ProtocolRequest,
        respond: ProtocolResponder,
    ) {
        let respond = self.readable(&request, respond);
        let caller = self.caller_of(&request);
        if caller == PageCaller::Stranger {
            return respond(status::error(status::FORBIDDEN, "origin not allowed"));
        }
        let respond: ProtocolResponder =
            Box::new(move |answer| respond(cross_host::readable_by(&caller, answer)));
        let Some(assignment) = self.origins.get(request.web_view) else {
            return respond(status::error(status::FORBIDDEN, "unknown web view"));
        };
        let Some(route) = parse(&self.scheme, &request.uri) else {
            return respond(status::error(status::BAD_REQUEST, "malformed crowbar url"));
        };
        if !admits(&assignment, &request, &route) {
            return respond(status::error(
                status::FORBIDDEN,
                "not allowed for this pane",
            ));
        }
        if let Some(answer) = cross_host::preflight(&request) {
            return respond(answer);
        }
        self.serve(
            Authorized {
                request,
                assignment,
                route,
            },
            respond,
        );
    }
}

#[cfg(test)]
mod tests {
    use protocol::{DaemonResponse, Error as TransportError, ExtensionId, PaneOrigin};
    use webview::ProtocolResponse;

    use crate::scheme::protocol::forwarding::CONTENT_TYPE;
    use crate::test_support::pane_fixture::{ask, ask_as, fixture, header_of, reply};
    use crate::test_support::view_ids;

    #[test]
    fn a_document_of_any_other_origin_is_refused_before_the_daemon() {
        let f = fixture();
        let strangers = ["null", "crowbar://host-1", "https://evil.example"];
        let asks = strangers
            .into_iter()
            .flat_map(|from| [("POST", from), ("OPTIONS", from)]);
        for (method, stranger) in asks {
            let asked = [
                ("Origin", stranger),
                ("Access-Control-Request-Method", "POST"),
            ];
            let answer = ask_as(&f, f.core, (method, "crowbar://local/v1/projects"), &asked);
            assert_eq!(answer.status, 403, "{method} from {stranger}");
            assert_eq!(
                header_of(&answer, "access-control-allow-origin"),
                None,
                "{method} from {stranger} is granted nothing"
            );
        }
        assert!(
            f.transport.seen.lock().unwrap().is_empty(),
            "nothing reached the daemon"
        );
    }

    #[test]
    fn the_shells_page_is_granted_its_own_origin_and_the_headers_panes_send() {
        let f = fixture();
        reply(&f, DaemonResponse::new(200, Vec::new(), b"ok".to_vec()));
        let answer = ask_as(
            &f,
            f.core,
            ("GET", "crowbar://host-1/v1/health"),
            &[("Origin", "crowbar://local")],
        );
        assert_eq!(answer.status, 200);
        assert_eq!(
            header_of(&answer, "access-control-allow-origin"),
            Some("crowbar://local")
        );
        let asked = [
            ("Origin", "crowbar://local"),
            ("Access-Control-Request-Method", "POST"),
            ("Access-Control-Request-Headers", "content-type, x-evil"),
        ];
        let preflight = ask_as(
            &f,
            f.core,
            ("OPTIONS", "crowbar://host-1/v1/projects"),
            &asked,
        );
        assert_eq!(preflight.status, 204);
        assert_eq!(
            header_of(&preflight, "access-control-allow-headers"),
            Some("content-type, idempotency-key"),
            "a fixed list, never the request's echo"
        );
    }

    #[test]
    fn a_post_from_an_unnamed_origin_needs_a_named_body_type() {
        const CASES: &[Option<&str>] = &[
            None,
            Some("text/plain"),
            Some("application/x-www-form-urlencoded"),
            Some("multipart/form-data; boundary=b"),
        ];
        let f = fixture();
        for content_type in CASES {
            let headers: Vec<(&str, &str)> = content_type
                .map(|value| ("content-type", value))
                .into_iter()
                .collect();
            let call = ("POST", "crowbar://local/v1/projects");
            let answer = ask_as(&f, f.core, call, &headers);
            assert_eq!(answer.status, 403, "{content_type:?}");
        }
        assert!(
            f.transport.seen.lock().unwrap().is_empty(),
            "nothing reached the daemon"
        );
    }

    #[test]
    fn a_sandboxed_frame_of_the_core_page_loads_an_extension_bundle_and_nothing_else() {
        const REFUSED: &[(&str, &str)] = &[
            ("GET", "crowbar://local/v1/projects"),
            ("GET", "crowbar://local/panes/core/chat/index.html"),
            ("GET", "crowbar://local/__crowbar/relay"),
            ("POST", "crowbar://local/__crowbar/menu"),
            ("POST", "crowbar://local/__crowbar/dropped-file"),
            ("POST", "crowbar://local/panes/ext/git/block.js"),
            ("OPTIONS", "crowbar://local/panes/ext/git/block.js"),
            ("GET", "crowbar://local/__crowbar/menu"),
            ("GET", "crowbar://local/__crowbar/dropped-file"),
            ("GET", "crowbar://build-box/panes/ext/git/block.js"),
        ];
        let f = fixture();
        let asked = [("Origin", "null"), ("content-type", "application/json")];
        let uri = "crowbar://local/panes/ext/git/block.js";
        let answer = ask_as(&f, f.core, ("GET", uri), &asked);
        assert_eq!(answer.status, 404, "admitted; the fixture holds no bundle");
        assert_eq!(header_of(&answer, "access-control-allow-origin"), Some("*"));
        let policy = header_of(&answer, "content-security-policy").unwrap_or_default();
        assert!(
            policy.contains("script-src crowbar://local/panes/ext/git/;"),
            "{policy}"
        );
        let lowercase = ask_as(&f, f.core, ("get", uri), &asked);
        assert_eq!(lowercase.status, 404, "any case of the method");
        let own_frame = ask_as(&f, f.ext, ("GET", uri), &asked);
        assert_eq!(own_frame.status, 403, "a frame of an extension page");
        for call in REFUSED {
            let refused = ask_as(&f, f.core, *call, &asked);
            let granted = header_of(&refused, "access-control-allow-origin");
            assert_eq!((refused.status, granted), (403, None), "{call:?}");
        }
        assert!(
            f.transport.seen.lock().unwrap().is_empty(),
            "nothing reached the daemon"
        );
    }

    #[test]
    fn core_bundle_files_are_served_with_their_media_type() {
        let f = fixture();
        let response = ask(&f, f.core, "crowbar://local/panes/core/chat/index.html");
        assert_eq!(response.status, 200, "status");
        assert!(
            response
                .headers
                .iter()
                .any(|(k, v)| k == CONTENT_TYPE && v == "text/html"),
            "mime"
        );
        assert_eq!(
            ask(&f, f.core, "crowbar://local/panes/core/nope.js").status,
            404,
            "missing file"
        );
    }

    #[test]
    fn every_extension_bundle_response_carries_the_fixed_policy_and_core_bundles_do_not() {
        let f = fixture();
        let own = ask(&f, f.ext, "crowbar://local/panes/ext/git/index.html");
        assert_eq!(own.status, 404, "no bundle is registered in the fixture");
        assert_eq!(
            header_of(&own, "content-security-policy"),
            Some(crate::scheme::guard::csp::EXTENSION_POLICY),
            "policy on an extension bundle response"
        );
        let core = ask(&f, f.core, "crowbar://local/panes/core/chat/index.html");
        assert_eq!(core.status, 200, "core page served");
        assert_eq!(
            header_of(&core, "content-security-policy"),
            None,
            "core bundles unchanged"
        );
    }

    #[test]
    fn daemon_requests_carry_the_origin_of_the_web_view() {
        let f = fixture();
        reply(&f, DaemonResponse::new(200, Vec::new(), b"ok".to_vec()));
        let response = ask(&f, f.core, "crowbar://local/v1/health?x=1");
        assert_eq!(
            (response.status, response.body),
            (200, b"ok".to_vec()),
            "passed through"
        );
        let seen = f.transport.seen.lock().unwrap();
        assert_eq!(seen[0].target().as_str(), "/v1/health?x=1", "path");
        assert_eq!(seen[0].origin(), &PaneOrigin::Core, "origin");
    }

    #[test]
    fn extension_webviews_are_confined_to_their_own_routes() {
        let f = fixture();
        assert_eq!(
            ask(&f, f.ext, "crowbar://local/v1/threads").status,
            403,
            "general api"
        );
        assert_eq!(
            ask(&f, f.ext, "crowbar://local/panes/core/chat/index.html").status,
            403,
            "core bundle"
        );
        assert!(
            f.transport.seen.lock().unwrap().is_empty(),
            "nothing reached the daemon"
        );
        reply(&f, DaemonResponse::new(204, Vec::new(), Vec::new()));
        assert_eq!(
            ask(&f, f.ext, "crowbar://local/v1/ext/git/ui/index.html").status,
            204,
            "own route"
        );
        assert_eq!(
            ask(&f, f.ext, "crowbar://build-box/v1/ext/git/action").status,
            403,
            "another host"
        );
        let seen = f.transport.seen.lock().unwrap();
        assert_eq!(
            seen[0].origin().extension(),
            ExtensionId::new("git").ok().as_ref(),
            "extension id forwarded"
        );
    }

    #[test]
    fn unknown_views_and_bad_urls_are_refused() {
        let f = fixture();
        let stranger = view_ids(3)[2];
        assert_eq!(
            ask(&f, stranger, "crowbar://local/v1/x").status,
            403,
            "unknown view"
        );
        assert_eq!(
            ask(&f, f.core, "http://local/v1/x").status,
            400,
            "foreign scheme"
        );
    }

    #[test]
    fn transport_errors_map_to_http_statuses() {
        let f = fixture();
        let cases = [
            (TransportError::UnknownHost("x".to_owned()), 404),
            (TransportError::Denied("no"), 403),
            (TransportError::Timeout, 504),
            (TransportError::HostUnavailable("down".into()), 502),
        ];
        for (error, status) in cases {
            *f.transport.answer.lock().unwrap() = Some(Err(error));
            assert_eq!(ask(&f, f.core, "crowbar://local/v1/x").status, status);
        }
    }

    #[test]
    fn a_pane_gets_a_relay_endpoint_scoped_to_itself() {
        let f = fixture();
        let core = ask(&f, f.core, "crowbar://local/__crowbar/relay");
        let ext = ask(&f, f.ext, "crowbar://local/__crowbar/relay");
        let url_of = |response: &ProtocolResponse| {
            let value: serde_json::Value = serde_json::from_slice(&response.body).unwrap();
            value["url"].as_str().unwrap().to_owned()
        };
        assert_eq!(core.status, 200, "status");
        assert_eq!(url_of(&core), "ws://127.0.0.1:1/p1", "core pane");
        assert_eq!(url_of(&ext), "ws://127.0.0.1:1/p2", "extension pane");
    }
}

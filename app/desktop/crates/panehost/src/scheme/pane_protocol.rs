use std::sync::Arc;

use protocol::{DaemonRequest, DaemonTransport, RelayScope};
use webview::{ProtocolHandler, ProtocolRequest, ProtocolResponder};

use crate::scheme::status;

use crate::catalog::PaneBundles;
use crate::scheme::access::authorized::Authorized;
use crate::scheme::access::cross_host;
use crate::scheme::access::page_caller::PageCaller;
use crate::scheme::access::policy::{allows, asks_with_json};
use crate::scheme::dropped::dropped_files::DroppedFiles;
use crate::scheme::dropped::dropped_route;
use crate::scheme::forwarding::{build_request, bundle_response, daemon_response, relay_response};
use crate::scheme::menu::menu_route;
use crate::scheme::menu::pane_menus::PaneMenus;
use crate::scheme::origin_table::OriginTable;
use crate::scheme::pane_tables::PaneTables;
use crate::scheme::route::{Route, parse};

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
            } => self.bundles.extensions.read(
                &self.transport,
                ((host, extension), path),
                Box::new(move |fetched| {
                    respond(
                        fetched.map_or_else(|error| daemon_response(Err(error)), bundle_response),
                    );
                }),
            ),
            Route::Relay { host } => {
                let scope = RelayScope::new(host, assignment.pane, assignment.origin);
                self.relay(scope, respond);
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

impl ProtocolHandler for PaneProtocol {
    fn handle(
        &self,
        request: ProtocolRequest,
        respond: ProtocolResponder,
    ) {
        let caller = cross_host::caller_of(&request);
        if caller == PageCaller::Stranger {
            return respond(status::error(status::FORBIDDEN, "origin not allowed"));
        }
        let respond: ProtocolResponder =
            Box::new(move |answer| respond(cross_host::readable_by(caller, answer)));
        let Some(assignment) = self.origins.get(request.web_view) else {
            return respond(status::error(status::FORBIDDEN, "unknown web view"));
        };
        let Some(route) = parse(&self.scheme, &request.uri) else {
            return respond(status::error(status::BAD_REQUEST, "malformed crowbar url"));
        };
        if !allows(&assignment, &route) || !asks_with_json(&request, &route) {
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
    use std::sync::Mutex;
    use std::sync::mpsc;

    use protocol::{
        DaemonResponse, Error as TransportError, ExtensionId, HostId, PaneId, PaneOrigin,
        RelayEndpoint, RelayScope,
    };
    use webview::{ParentWindow, ProtocolResponse};

    use super::*;
    use crate::catalog::{BundleAsset, BundleSource};
    use crate::scheme::forwarding::CONTENT_TYPE;
    use crate::scheme::origin_table::assignment::Assignment;
    use crate::test_support::blank_config;

    struct Recording {
        seen: Mutex<Vec<DaemonRequest>>,
        answer: Mutex<Option<protocol::Result<DaemonResponse>>>,
    }

    impl DaemonTransport for Recording {
        fn request(
            &self,
            request: DaemonRequest,
            respond: protocol::Responder,
        ) {
            self.seen.lock().unwrap().push(request);
            let answer = self.answer.lock().unwrap().take();
            respond(answer.unwrap_or(Err(TransportError::Timeout)));
        }

        fn relay_endpoint(
            &self,
            scope: &RelayScope,
        ) -> protocol::Result<RelayEndpoint> {
            Ok(RelayEndpoint::new(
                format!("ws://127.0.0.1:1/{}", scope.pane()),
                "token",
            ))
        }
    }

    struct Files;

    impl BundleSource for Files {
        fn read(
            &self,
            path: &str,
        ) -> Option<BundleAsset> {
            (path == "chat/index.html").then(|| BundleAsset {
                mime: "text/html",
                bytes: b"<p>".to_vec(),
            })
        }
    }

    fn view_ids(count: usize) -> Vec<webview::Id> {
        let host = webview::Host::with_platform(std::rc::Rc::new(webview::MockPlatform::default()));
        let view = |_| {
            let config = blank_config(webview::Kind::Core);
            host.create_in(ParentWindow::X11(1), config).unwrap().id()
        };
        (0..count).map(view).collect()
    }

    struct Fixture {
        protocol: PaneProtocol,
        transport: Arc<Recording>,
        core: webview::Id,
        ext: webview::Id,
    }

    fn fixture() -> Fixture {
        let transport = Arc::new(Recording {
            seen: Mutex::new(Vec::new()),
            answer: Mutex::new(None),
        });
        let origins = OriginTable::default();
        let ids = view_ids(2);
        let page = |pane: &str, origin| Assignment {
            pane: PaneId::new(pane).unwrap(),
            origin,
            host: HostId::new("local").unwrap(),
        };
        origins.set(ids[0], page("p1", PaneOrigin::Core));
        let git = PaneOrigin::Extension(ExtensionId::new("git").unwrap());
        origins.set(ids[1], page("p2", git));
        let protocol = PaneProtocol::new(
            "crowbar",
            Arc::clone(&transport) as Arc<dyn DaemonTransport>,
            PaneBundles {
                core: Arc::new(Files),
                extensions: crate::test_support::no_extension_bundles(),
            },
            PaneTables {
                origins,
                ..PaneTables::default()
            },
        );
        Fixture {
            protocol,
            transport,
            core: ids[0],
            ext: ids[1],
        }
    }

    fn reply(
        f: &Fixture,
        response: DaemonResponse,
    ) {
        *f.transport.answer.lock().unwrap() = Some(Ok(response));
    }

    fn ask(
        f: &Fixture,
        view: webview::Id,
        uri: &str,
    ) -> ProtocolResponse {
        ask_as(f, view, ("GET", uri), &[])
    }

    fn ask_as(
        f: &Fixture,
        view: webview::Id,
        request: (&str, &str),
        headers: &[(&str, &str)],
    ) -> ProtocolResponse {
        let (method, uri) = request;
        let (sender, receiver) = mpsc::channel();
        let request = ProtocolRequest {
            web_view: view,
            uri: uri.into(),
            method: method.into(),
            headers: headers
                .iter()
                .map(|(key, value)| ((*key).to_owned(), (*value).to_owned()))
                .collect(),
            body: Vec::new(),
        };
        f.protocol.handle(
            request,
            Box::new(move |response| sender.send(response).unwrap()),
        );
        receiver.recv().unwrap()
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
            let answer = ask_as(&f, f.core, (method, "crowbar://local/v0/projects"), &asked);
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
            ("GET", "crowbar://host-1/v0/health"),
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
            ("OPTIONS", "crowbar://host-1/v0/projects"),
            &asked,
        );
        assert_eq!(preflight.status, 204);
        assert_eq!(
            header_of(&preflight, "access-control-allow-headers"),
            Some("content-type, idempotency-key, crowbar-discard-work"),
            "a fixed list, never the request's echo"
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
    fn daemon_requests_carry_the_origin_of_the_web_view() {
        let f = fixture();
        reply(&f, DaemonResponse::new(200, Vec::new(), b"ok".to_vec()));
        let response = ask(&f, f.core, "crowbar://local/v0/health?x=1");
        assert_eq!(
            (response.status, response.body),
            (200, b"ok".to_vec()),
            "passed through"
        );
        let seen = f.transport.seen.lock().unwrap();
        assert_eq!(seen[0].target().as_str(), "/v0/health?x=1", "path");
        assert_eq!(seen[0].origin(), &PaneOrigin::Core, "origin");
    }

    #[test]
    fn extension_webviews_are_confined_to_their_own_routes() {
        let f = fixture();
        assert_eq!(
            ask(&f, f.ext, "crowbar://local/v0/threads").status,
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
            ask(&f, stranger, "crowbar://local/v0/x").status,
            403,
            "unknown view"
        );
        assert_eq!(
            ask(&f, f.core, "http://local/v0/x").status,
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
            assert_eq!(ask(&f, f.core, "crowbar://local/v0/x").status, status);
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

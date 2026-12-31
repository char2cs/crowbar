use std::sync::{Arc, Mutex, mpsc};

use protocol::{DaemonResponse, DaemonTransport, ExtensionId, HostId, PaneId, PaneOrigin};
use webview::{ProtocolHandler, ProtocolRequest, ProtocolResponse};

use super::double::core_files::Files;
use super::double::recording_transport::Recording;
use super::view_ids;
use crate::Assignment;
use crate::OriginTable;
use crate::PaneProtocol;
use crate::PaneTables;
use crate::catalog::{ExtensionBundles, PaneBundles};

pub(crate) struct Fixture {
    pub(crate) protocol: PaneProtocol,
    pub(crate) transport: Arc<Recording>,
    pub(crate) core: webview::Id,
    pub(crate) ext: webview::Id,
    pub(crate) paired: webview::Id,
}

pub(crate) fn fixture() -> Fixture {
    fixture_with(super::no_extension_bundles())
}

pub(crate) fn fixture_with(extensions: ExtensionBundles) -> Fixture {
    let transport = Arc::new(Recording {
        seen: Mutex::new(Vec::new()),
        answer: Mutex::new(None),
    });
    let origins = OriginTable::default();
    let ids = view_ids(3);
    let page = |pane: &str, (host, origin): (&str, PaneOrigin)| Assignment {
        pane: PaneId::new(pane).unwrap(),
        origin,
        host: HostId::new(host).unwrap(),
    };
    origins.set(ids[0], page("p1", ("local", PaneOrigin::Core)));
    let git = PaneOrigin::Extension(ExtensionId::new("git").unwrap());
    origins.set(ids[1], page("p2", ("local", git.clone())));
    origins.set(ids[2], page("p3", ("build-box", git)));
    let protocol = PaneProtocol::new(
        "crowbar",
        Arc::clone(&transport) as Arc<dyn DaemonTransport>,
        PaneBundles {
            core: Arc::new(Files {
                page: "chat/index.html",
            }),
            extensions,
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
        paired: ids[2],
    }
}

pub(crate) fn reply(
    f: &Fixture,
    response: DaemonResponse,
) {
    *f.transport.answer.lock().unwrap() = Some(Ok(response));
}

pub(crate) fn ask(
    f: &Fixture,
    view: webview::Id,
    uri: &str,
) -> ProtocolResponse {
    ask_as(f, view, ("GET", uri), &[])
}

pub(crate) fn ask_as(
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

pub(crate) fn header_of<'a>(
    response: &'a ProtocolResponse,
    name: &str,
) -> Option<&'a str> {
    response
        .headers
        .iter()
        .find(|(key, _)| key.eq_ignore_ascii_case(name))
        .map(|(_, value)| value.as_str())
}

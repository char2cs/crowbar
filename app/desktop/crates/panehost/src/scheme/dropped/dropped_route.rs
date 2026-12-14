use protocol::PaneId;
use webview::{ProtocolRequest, ProtocolResponder, ProtocolResponse};

use crate::scheme::dropped::dropped_files::DroppedFiles;
use crate::scheme::dropped::read_answer::ReadAnswer;
use crate::scheme::dropped::read_body::ReadBody;
use crate::scheme::dropped::refusal::Refusal;
use crate::scheme::status;

pub(crate) fn read(
    files: &DroppedFiles,
    (pane, request): (PaneId, ProtocolRequest),
    respond: ProtocolResponder,
) {
    let Ok(ReadBody { path, limit }) = serde_json::from_slice(&request.body) else {
        return respond(status::error(status::BAD_REQUEST, "malformed read"));
    };
    let files = files.clone();
    let mut reply = ReadAnswer(Some(respond));
    let spawned = std::thread::Builder::new()
        .name("crowbar-dropped-file".into())
        .spawn(move || reply.send(answer(files.read(&pane, &path, limit))));
    if let Err(error) = spawned {
        tracing::error!(%error, "could not start reading a dropped file");
    }
}

fn answer(read: Result<Vec<u8>, Refusal>) -> ProtocolResponse {
    match read {
        Ok(body) => ProtocolResponse {
            status: status::OK,
            headers: vec![("content-type".into(), "application/octet-stream".into())],
            body,
        },
        Err(Refusal::NotGranted) => status::error(status::FORBIDDEN, "not a file dropped here"),
        Err(Refusal::NotAFile) => status::error(status::BAD_REQUEST, "not a file"),
        Err(Refusal::Unreadable(error)) => {
            tracing::debug!(%error, "a dropped file could not be read");
            status::error(status::NOT_FOUND, "unreadable")
        },
        Err(Refusal::TooLarge) => status::error(status::PAYLOAD_TOO_LARGE, "over the limit"),
    }
}

#[cfg(test)]
mod tests {
    use std::sync::{Arc, mpsc};

    use protocol::{DaemonTransport, ExtensionId, HostId, PaneOrigin};
    use webview::{ParentWindow, ProtocolHandler};

    use super::*;
    use crate::catalog::PaneBundles;
    use crate::scheme::{Assignment, OriginTable, PaneMenus, PaneProtocol, PaneTables};
    use crate::test_support::{MemoryDisk, Revocations, blank_config};

    const URI: &str = "crowbar://local/__crowbar/dropped-file";
    const JSON: &str = "application/json";

    struct Fixture {
        protocol: PaneProtocol,
        files: DroppedFiles,
        disk: Arc<MemoryDisk>,
        views: Vec<webview::Id>,
    }

    fn fixture() -> Fixture {
        let host = webview::Host::with_platform(std::rc::Rc::new(webview::MockPlatform::default()));
        let views: Vec<webview::Id> = (0..3)
            .map(|_| {
                let config = blank_config(webview::Kind::Core);
                host.create_in(ParentWindow::X11(1), config).unwrap().id()
            })
            .collect();
        let origins = OriginTable::default();
        let page = |pane: &str, origin| Assignment {
            pane: PaneId::new(pane).unwrap(),
            origin,
            host: HostId::new("local").unwrap(),
        };
        origins.set(views[0], page("p1", PaneOrigin::Core));
        origins.set(views[1], page("p2", PaneOrigin::Core));
        let git = PaneOrigin::Extension(ExtensionId::new("git").unwrap());
        origins.set(views[2], page("p1", git));
        let disk = Arc::new(MemoryDisk::default());
        let files = DroppedFiles::new(Arc::<MemoryDisk>::clone(&disk));
        let bundles = PaneBundles {
            core: Arc::new(crate::catalog::DirBundle::new("/nonexistent")),
            extensions: crate::test_support::no_extension_bundles(),
        };
        let transport = Arc::new(Revocations::default()) as Arc<dyn DaemonTransport>;
        let tables = PaneTables {
            origins,
            menus: PaneMenus::default(),
            installs: crate::catalog::Installs::default(),
            ide_tabs: crate::catalog::IdeTabs::default(),
            dropped: files.clone(),
        };
        let protocol = PaneProtocol::new("crowbar", transport, bundles, tables);
        Fixture {
            protocol,
            files,
            disk,
            views,
        }
    }

    fn ask(
        f: &Fixture,
        (view, kind): (webview::Id, &str),
        body: &serde_json::Value,
    ) -> ProtocolResponse {
        let (sender, receiver) = mpsc::channel();
        let request = ProtocolRequest {
            web_view: view,
            uri: URI.into(),
            method: "POST".into(),
            headers: vec![("Content-Type".into(), kind.into())],
            body: body.to_string().into_bytes(),
        };
        f.protocol.handle(
            request,
            Box::new(move |response| sender.send(response).unwrap()),
        );
        receiver.recv().unwrap()
    }

    #[test]
    fn a_core_pane_reads_the_bytes_of_a_file_dropped_on_it() {
        let f = fixture();
        let path = f.disk.file("/drop/pic.png", b"pixels");
        let name = path.display().to_string();
        f.files
            .grant(&PaneId::new("p1").unwrap(), std::slice::from_ref(&path));
        let body = serde_json::json!({ "path": name, "limit": 6 });
        let read = ask(&f, (f.views[0], JSON), &body);
        assert_eq!((read.status, read.body), (200, b"pixels".to_vec()), "read");
        let small = serde_json::json!({ "path": name, "limit": 5 });
        let none = serde_json::json!({});
        let (core, other, ext) = (f.views[0], f.views[1], f.views[2]);
        let refused = [
            ((core, JSON), &small, 413, "over the limit"),
            ((other, JSON), &body, 403, "another pane"),
            ((ext, JSON), &body, 403, "an extension"),
            ((core, "text/plain"), &body, 403, "no preflight"),
            ((core, JSON), &none, 400, "no path"),
        ];
        for (caller, asked, status, why) in refused {
            assert_eq!(ask(&f, caller, asked).status, status, "{why}");
        }
    }
}

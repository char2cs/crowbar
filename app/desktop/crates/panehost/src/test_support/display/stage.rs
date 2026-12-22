use std::sync::{Arc, Mutex, mpsc};
use std::time::Duration;

use protocol::{DaemonTransport, HostId, PaneId, PaneOrigin};
use webview::{Bounds, Host, HostConfig, Kind, ParentWindow, Placement, Visibility};
use x11rb::rust_connection::RustConnection;

use crate::catalog::{BundleAsset, BundleSource, ExtensionBundles, PaneBundles};
use crate::pane_host::slot::{Config, Factory, Gate, Inbound, IpcMessage, Origin, Request, Slot};
use crate::scheme::{Assignment, DroppedFiles, OriginTable, PaneProtocol, PaneTables};
use crate::test_support::display::bundle_daemon::{BundleDaemon, Digests};
use crate::test_support::display::parent_window::parent_window;
use crate::test_support::double::recording_transport::Recording;

pub(crate) type TestResult<T = ()> = Result<T, Box<dyn std::error::Error>>;

const WAIT: Duration = Duration::from_secs(30);
const SIDE: u16 = 100;

struct Pages(Vec<(&'static str, String)>);

impl BundleSource for Pages {
    fn read(
        &self,
        path: &str,
    ) -> Option<BundleAsset> {
        let (_, html) = self.0.iter().find(|(name, _)| *name == path)?;
        Some(BundleAsset {
            mime: "text/html",
            bytes: html.as_bytes().to_vec(),
        })
    }
}

pub(crate) struct Stage {
    factory: Factory,
    origins: OriginTable,
    messages: mpsc::Receiver<IpcMessage>,
    parent: (RustConnection, u32),
    pub(crate) transport: Arc<Recording>,
}

fn forwarded(inbox: async_channel::Receiver<Inbound>) -> mpsc::Receiver<IpcMessage> {
    let (sender, messages) = mpsc::channel();
    std::thread::spawn(move || {
        let posted = std::iter::from_fn(|| inbox.recv_blocking().ok());
        let pages = posted.filter_map(|inbound| match inbound.0 {
            Origin::Page(message) => Some(message),
            Origin::Host { .. } => None,
        });
        pages
            .map(|message| sender.send(message))
            .take_while(Result::is_ok)
            .count()
    });
    messages
}

impl Stage {
    pub(crate) fn new(pages: Vec<(&'static str, String)>) -> TestResult<Self> {
        let transport = Arc::new(Recording {
            seen: Mutex::default(),
            answer: Mutex::default(),
        });
        let origins = OriginTable::default();
        let bundles = PaneBundles {
            core: Arc::new(Pages(pages)),
            extensions: ExtensionBundles::new(Arc::new(Digests)),
        };
        let tables = PaneTables {
            origins: origins.clone(),
            ..PaneTables::default()
        };
        let daemon = Arc::new(BundleDaemon(Arc::clone(&transport))) as Arc<dyn DaemonTransport>;
        let protocol = PaneProtocol::new("crowbar", daemon, bundles, tables);
        let webviews = Host::native(HostConfig {
            scheme: "crowbar".into(),
            protocol: Arc::new(protocol),
            data_dir: None,
        })?;
        let (sink, inbox) = async_channel::unbounded();
        let config = Config {
            scheme: "crowbar".into(),
            host: HostId::new("local")?,
            page_handler: None,
        };
        let gate = Arc::new(Gate::new(sink));
        Ok(Self {
            factory: Factory::new(webviews, config, gate, DroppedFiles::default()),
            origins,
            messages: forwarded(inbox),
            parent: parent_window(SIDE)?,
            transport,
        })
    }

    pub(crate) fn open(
        &self,
        page: &str,
    ) -> TestResult<Slot> {
        let side = f64::from(SIDE);
        let bounds = Bounds {
            x: 0.0,
            y: 0.0,
            width: side,
            height: side,
        };
        let slot = self.factory.create(Request {
            parent: ParentWindow::X11(self.parent.1),
            kind: Kind::Core,
            placement: Placement::whole(bounds),
        })?;
        let pane = PaneId::new(page)?;
        let generation = slot.owner.assign(pane.clone());
        let assignment = Assignment {
            pane,
            origin: PaneOrigin::Core,
            host: HostId::new("local")?,
        };
        self.origins.set(slot.handle.id(), assignment);
        slot.handle.set_visibility(Visibility::Shown)?;
        let url = format!("crowbar://local/panes/core/{page}?g={generation}");
        slot.handle.navigate(&url)?;
        Ok(slot)
    }

    pub(crate) fn heard_until(
        &self,
        page: &str,
        last: &str,
    ) -> Vec<String> {
        std::iter::from_fn(|| self.messages.recv_timeout(WAIT).ok())
            .filter(|message| message.pane.as_str() == page)
            .map(|message| message.text)
            .take_while(|text| text != last)
            .collect()
    }
}

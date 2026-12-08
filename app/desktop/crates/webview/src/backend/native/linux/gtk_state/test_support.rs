use std::sync::Arc;
use std::sync::mpsc;
use std::time::{Duration, Instant};

use gtk::glib::{self, Cast as _};
use gtk::prelude::WidgetExt as _;
use platform::{InputFocus, PageParent, PageShape};

use crate::backend::host_config::HostConfig;
use crate::backend::native::linux::gtk_state::GtkState;
use crate::scheme::ProtocolRequest;
use crate::scheme::ProtocolResponse;
use crate::scheme::{ProtocolHandler, ProtocolResponder};
use crate::view::Bounds;
use crate::view::Config;
use crate::view::Kind;
use crate::view::Visibility;

const SAVE_PAGE: &str =
    "<script>fetch('crowbar://app/save', { method: 'PUT', body: 'payload' })</script>";
const PAGE_WAIT: Duration = Duration::from_secs(30);

pub(super) fn rect(
    x: f64,
    y: f64,
    width: f64,
    height: f64,
) -> Bounds {
    Bounds {
        x,
        y,
        width,
        height,
    }
}

pub(super) struct Recording(pub(super) mpsc::Sender<ProtocolRequest>);

impl ProtocolHandler for Recording {
    fn handle(
        &self,
        request: ProtocolRequest,
        respond: ProtocolResponder,
    ) {
        let body = [SAVE_PAGE, "{}"][usize::from(!request.uri.ends_with("/page"))];
        self.0.send(request).unwrap();
        respond(ProtocolResponse {
            status: 200,
            headers: vec![("content-type".into(), "text/html".into())],
            body: body.as_bytes().to_vec(),
        });
    }
}

pub(super) fn state_serving(protocol: Arc<dyn ProtocolHandler>) -> GtkState {
    let config = HostConfig {
        scheme: "crowbar".into(),
        protocol,
        data_dir: None,
    };
    let x = (
        InputFocus::connect().unwrap(),
        PageShape::connect().unwrap(),
        PageParent::connect().unwrap(),
    );
    GtkState::new(config, x)
}

pub(super) fn config_at(
    url: &str,
    bounds: Bounds,
) -> Config {
    Config {
        url: url.into(),
        bounds,
        kind: Kind::Core,
        visibility: Visibility::Shown,
        background: None,
        initialization_script: None,
        on_ipc: Arc::new(|_| {}),
        on_page: None,
    }
}

fn pump_once(
    requests: &mpsc::Receiver<ProtocolRequest>,
    deadline: Instant,
) -> Option<ProtocolRequest> {
    gtk::main_iteration_do(true);
    let saved = requests.try_iter().find(|request| request.method == "PUT");
    assert!(
        saved.is_some() || Instant::now() < deadline,
        "the page's PUT never reached the protocol handler"
    );
    saved
}

pub(super) fn pump_until_save(requests: &mpsc::Receiver<ProtocolRequest>) -> ProtocolRequest {
    glib::timeout_add_local_once(PAGE_WAIT, || {});
    let deadline = Instant::now() + PAGE_WAIT;
    std::iter::repeat_with(|| pump_once(requests, deadline))
        .flatten()
        .next()
        .unwrap()
}

pub(super) fn x11_parent() -> (gtk::Window, u32) {
    let window = gtk::Window::new(gtk::WindowType::Toplevel);
    window.show_all();
    let xid = window
        .window()
        .and_then(|window| window.downcast::<gdkx11::X11Window>().ok())
        .and_then(|window| u32::try_from(window.xid()).ok())
        .unwrap();
    (window, xid)
}

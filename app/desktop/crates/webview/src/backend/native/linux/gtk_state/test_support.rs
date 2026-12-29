use std::cell::Cell;
use std::rc::Rc;
use std::sync::Arc;
use std::sync::mpsc;
use std::time::{Duration, Instant};

use gtk::gdk;
use gtk::glib::{self, Cast as _};
use gtk::prelude::{WidgetExt as _, WidgetExtManual as _};
use platform::{InputFocus, PageParent, PageShape};
use wry::WebViewExtUnix as _;
use x11rb::connection::Connection as _;
use x11rb::protocol::Event;
use x11rb::protocol::xproto::{
    BUTTON_PRESS_EVENT, BUTTON_RELEASE_EVENT, ChangeWindowAttributesAux, ClientMessageEvent,
    ConnectionExt as _, EventMask as WatchedEvents, MapState,
};
use x11rb::protocol::xtest::ConnectionExt as _;
use x11rb::rust_connection::RustConnection;
use x11rb::wrapper::ConnectionExt as _;
use x11rb::{CURRENT_TIME, NONE};

use crate::backend::host_config::HostConfig;
use crate::backend::native::linux::gtk_state::GtkState;
use crate::backend::native::linux::gtk_state::page::page_focus;
use crate::error::Error;
use crate::hosted_page::scheme::{
    ProtocolHandler, ProtocolRequest, ProtocolResponder, ProtocolResponse,
};
use crate::hosted_page::view::{Bounds, Config, Id, Kind, ParentWindow, Visibility};

const LEFT_BUTTON: u8 = 1;
const MOVE: u32 = 8;
const FROM_APPLICATION: u32 = 1;
pub(super) const PAGE_WAIT: Duration = Duration::from_secs(30);
const SAVE_PAGE: &str =
    "<script>fetch('crowbar://app/save', { method: 'PUT', body: 'payload' })</script>";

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
    let viewable = Rc::new(Cell::new(false));
    let seen = Rc::clone(&viewable);
    window.add_events(gdk::EventMask::VISIBILITY_NOTIFY_MASK);
    window.connect_event(move |_, event| {
        seen.set(seen.get() || event.event_type() == gdk::EventType::VisibilityNotify);
        glib::Propagation::Proceed
    });
    window.show_all();
    while !viewable.get() {
        gtk::main_iteration_do(true);
    }
    let xid = window
        .window()
        .and_then(|window| window.downcast::<gdkx11::X11Window>().ok())
        .and_then(|window| u32::try_from(window.xid()).ok())
        .unwrap();
    (window, xid)
}

fn mapped_within(parent: u32) -> usize {
    gdk::Display::default().unwrap().sync();
    let (connection, _) = RustConnection::connect(None).unwrap();
    let within = connection.query_tree(parent).unwrap().reply().unwrap();
    let mapped = |window: &&u32| {
        let asked = connection.get_window_attributes(**window).unwrap();
        asked.reply().unwrap().map_state != MapState::UNMAPPED
    };
    within.children.iter().filter(mapped).count()
}

pub(super) fn a_page_created_out_of_sight_covers_nothing_until_it_is_shown() {
    let mut state = state_serving(Arc::new(Recording(mpsc::channel().0)));
    let (_window, parent) = x11_parent();
    let config = Config {
        visibility: Visibility::Hidden,
        ..config_at("about:blank", rect(0.0, 0.0, 10.0, 10.0))
    };
    let own = mapped_within(parent);
    let within = ParentWindow::X11(parent);
    state.create(Id(1), within, &config).unwrap();
    assert_eq!(mapped_within(parent), own, "created out of sight");
    state.set_visibility(Id(1), Visibility::Shown).unwrap();
    assert_eq!(mapped_within(parent), own + 1, "shown");
}

fn pointer_at(
    connection: &RustConnection,
    root: u32,
    (x, y): (i16, i16),
) {
    connection
        .warp_pointer(NONE, root, 0, 0, 0, 0, x, y)
        .unwrap();
    connection.sync().unwrap();
}

fn button(
    connection: &RustConnection,
    root: u32,
    event: u8,
) {
    connection
        .xtest_fake_input(event, LEFT_BUTTON, CURRENT_TIME, root, 0, 0, 0)
        .unwrap();
    connection.sync().unwrap();
}

fn first_move_request(
    connection: &RustConnection,
    asked: u32,
) -> ClientMessageEvent {
    std::iter::repeat_with(|| connection.wait_for_event().unwrap())
        .find_map(|event| match event {
            Event::ClientMessage(message) if message.type_ == asked => Some(message),
            _ => None,
        })
        .unwrap()
}

pub(super) fn a_header_drag_asks_for_a_move_at_the_pointer_only_while_the_button_is_down() {
    let (sender, _requests) = mpsc::channel();
    let mut state = state_serving(Arc::new(Recording(sender)));
    let (_window, parent) = x11_parent();
    let config = config_at("about:blank", rect(0.0, 0.0, 10.0, 10.0));
    state
        .create(Id(1), ParentWindow::X11(parent), &config)
        .unwrap();
    let (connection, screen) = RustConnection::connect(None).unwrap();
    let root = connection.setup().roots[screen].root;
    let watch = ChangeWindowAttributesAux::new().event_mask(WatchedEvents::SUBSTRUCTURE_NOTIFY);
    connection.change_window_attributes(root, &watch).unwrap();
    let asked = connection
        .intern_atom(false, b"_NET_WM_MOVERESIZE")
        .unwrap()
        .reply()
        .unwrap()
        .atom;
    pointer_at(&connection, root, (300, 90));
    page_focus::drag_window(state.live(Id(1)).unwrap());
    pointer_at(&connection, root, (210, 70));
    button(&connection, root, BUTTON_PRESS_EVENT);
    page_focus::drag_window(state.live(Id(1)).unwrap());
    button(&connection, root, BUTTON_RELEASE_EVENT);
    let heard = first_move_request(&connection, asked);
    assert_eq!(heard.window, parent, "the shell window moves");
    assert_eq!(
        heard.data.as_data32(),
        [210, 70, MOVE, u32::from(LEFT_BUTTON), FROM_APPLICATION],
        "the first request is the one made with the button down, at the pointer"
    );
}

fn finished_loading(state: &GtkState) -> bool {
    use webkit2gtk::WebViewExt as _;
    let view = state.live(Id(1)).unwrap().view.webview();
    !view.is_loading() && view.estimated_load_progress() >= 1.0
}

pub(super) fn a_page_answers_the_script_asked_of_it_and_an_unknown_view_is_refused() {
    let mut state = state_serving(Arc::new(Recording(mpsc::channel().0)));
    let (_window, parent) = x11_parent();
    let config = config_at("data:text/html,<p>x</p>", rect(0.0, 0.0, 10.0, 10.0));
    state
        .create(Id(1), ParentWindow::X11(parent), &config)
        .unwrap();
    let loaded = Instant::now() + PAGE_WAIT;
    while !finished_loading(&state) && Instant::now() < loaded {
        gtk::main_iteration_do(false);
    }
    let (sink, answers) = mpsc::channel();
    let reply = Box::new(move |text| sink.send(text).unwrap_or_default());
    state.ask(Id(1), "1+1", reply).unwrap();
    let deadline = Instant::now() + PAGE_WAIT;
    let answer = std::iter::repeat_with(|| {
        gtk::main_iteration_do(true);
        answers.try_recv().ok()
    })
    .take_while(|_| Instant::now() < deadline)
    .flatten()
    .next();
    assert_eq!(answer.as_deref(), Some("2"));
    let refused = state.ask(Id(2), "1", Box::new(drop));
    assert!(
        matches!(refused, Err(Error::UnknownWebView(_))),
        "{refused:?}"
    );
}

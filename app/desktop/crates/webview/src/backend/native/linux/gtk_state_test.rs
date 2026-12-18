use std::sync::mpsc;
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};

use std::cell::Cell;
use std::rc::Rc;

use gtk::prelude::{BoxExt as _, ContainerExt as _, GtkSettingsExt as _};
use platform::MotionPreference;

use super::*;
use crate::backend::native::linux::surface::desktop_settings::follow_animations;
use crate::hosted_page::scheme::ProtocolRequest;
use crate::hosted_page::scheme::ProtocolResponse;
use crate::hosted_page::scheme::{ProtocolHandler, ProtocolResponder};
use crate::hosted_page::view::Bounds;
use crate::hosted_page::view::Color;
use crate::hosted_page::view::Visibility;
use crate::test_support::x11_windows::{transient_for, xid};

const SAVE_PAGE: &str =
    "<script>fetch('crowbar://app/save', { method: 'PUT', body: 'payload' })</script>";
const PAGE_WAIT: Duration = Duration::from_secs(30);

fn rect(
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

struct Silent;

impl ProtocolHandler for Silent {
    fn handle(
        &self,
        _request: ProtocolRequest,
        _respond: ProtocolResponder,
    ) {
    }
}

struct Recording(mpsc::Sender<ProtocolRequest>);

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

fn state_serving(protocol: Arc<dyn ProtocolHandler>) -> GtkState {
    let config = HostConfig {
        scheme: "crowbar".into(),
        protocol,
        data_dir: None,
    };
    let x = (
        InputFocus::connect().unwrap(),
        PageShape::connect().unwrap(),
    );
    GtkState::new(config, x)
}

fn config_at(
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

fn pump_until_save(requests: &mpsc::Receiver<ProtocolRequest>) -> ProtocolRequest {
    glib::timeout_add_local_once(PAGE_WAIT, || {});
    let deadline = Instant::now() + PAGE_WAIT;
    std::iter::repeat_with(|| pump_once(requests, deadline))
        .flatten()
        .next()
        .unwrap()
}

fn a_parent_that_is_not_an_x11_window_is_refused() {
    let mut state = state_serving(Arc::new(Silent));
    let config = config_at("about:blank", rect(0.0, 0.0, 1.0, 1.0));
    let refused = state.create(Id(1), ParentWindow::AppKit(1), &config);
    assert!(
        matches!(refused, Err(Error::UnsupportedParent(_))),
        "refused"
    );
}

fn a_page_request_body_reaches_the_protocol_handler() {
    let (sender, requests) = mpsc::channel();
    let mut state = state_serving(Arc::new(Recording(sender)));
    let config = config_at("crowbar://app/page", rect(0.0, 0.0, 100.0, 100.0));
    let host = gtk::Fixed::new();
    let _view = common_attributes(state.builder_for(&Kind::Core), "wv-1", &config)
        .build_gtk(&host)
        .unwrap();
    let window = gtk::Window::new(gtk::WindowType::Toplevel);
    window.add(&host);
    window.show_all();
    assert_eq!(pump_until_save(&requests).body, b"payload", "the PUT body");
}

fn only_focus_inside_the_view_lays_it_out() {
    let window = gtk::Window::new(gtk::WindowType::Toplevel);
    let row = gtk::Box::new(gtk::Orientation::Horizontal, 0);
    let view = gtk::Box::new(gtk::Orientation::Vertical, 0);
    let inside = gtk::Button::new();
    let outside = gtk::Button::new();
    view.set_can_focus(true);
    view.pack_start(&inside, true, true, 0);
    row.pack_start(&view, true, true, 0);
    row.pack_start(&outside, true, true, 0);
    window.add(&row);
    window.show_all();
    lay_out_overlays(&window, view.upcast_ref());
    let allocations = Rc::new(Cell::new(0));
    let counted = Rc::clone(&allocations);
    view.connect_size_allocate(move |_, _| counted.set(counted.get() + 1));
    let cases: [(&gtk::Widget, usize, &str); 3] = [
        (view.upcast_ref(), 0, "the view itself"),
        (outside.upcast_ref(), 0, "a widget beside the view"),
        (inside.upcast_ref(), 1, "a widget inside the view"),
    ];
    for (focused, laid_out, case) in cases {
        allocations.set(0);
        inside.queue_resize();
        window.set_focus(Some(focused));
        assert_eq!(allocations.get(), laid_out, "focus on {case}");
    }
}

const DARK: Color = Color {
    red: 18,
    green: 18,
    blue: 16,
    alpha: 255,
};
const LIGHT: Color = Color {
    red: 253,
    green: 253,
    blue: 252,
    alpha: 255,
};

fn x11_parent() -> (gtk::Window, u32) {
    let window = gtk::Window::new(gtk::WindowType::Toplevel);
    window.show_all();
    let xid = window
        .window()
        .and_then(|window| window.downcast::<gdkx11::X11Window>().ok())
        .and_then(|window| u32::try_from(window.xid()).ok())
        .unwrap();
    (window, xid)
}

fn shows(
    state: &GtkState,
    color: Color,
) -> bool {
    use webkit2gtk::WebViewExt as _;
    let shown = state.live(Id(1)).unwrap().view.webview().background_color();
    let channels = [shown.red(), shown.green(), shown.blue(), shown.alpha()];
    let wanted = [color.red, color.green, color.blue, color.alpha];
    channels
        .iter()
        .zip(wanted)
        .all(|(shown, wanted)| (shown - f64::from(wanted) / 255.0).abs() < 1e-6)
}

fn a_view_shows_the_background_it_is_given() {
    let mut state = state_serving(Arc::new(Silent));
    let (_window, parent) = x11_parent();
    let config = Config {
        background: Some(DARK),
        ..config_at("about:blank", rect(0.0, 0.0, 10.0, 10.0))
    };
    state
        .create(Id(1), ParentWindow::X11(parent), &config)
        .unwrap();
    assert!(shows(&state, DARK), "the background it was created with");
    state.set_background(Id(1), LIGHT).unwrap();
    assert!(shows(&state, LIGHT), "the background it was given later");
}

#[test]
#[ignore = "needs display"]
fn live_gtk_web_views() {
    gtk::init().unwrap();
    a_parent_that_is_not_an_x11_window_is_refused();
    a_view_shows_the_background_it_is_given();
    a_page_request_body_reaches_the_protocol_handler();
    only_focus_inside_the_view_lays_it_out();
    the_chooser_is_transient_for_the_shell_window();
    the_motion_preference_follows_the_animations_setting();
}

fn the_motion_preference_follows_the_animations_setting() {
    let settings = gtk::Settings::default().unwrap();
    settings.set_gtk_enable_animations(true);
    let heard = Arc::new(Mutex::new(Vec::new()));
    let log = Arc::clone(&heard);
    follow_animations(Arc::new(move |told| log.lock().unwrap().push(told)));
    settings.set_gtk_enable_animations(false);
    let want = [MotionPreference::Full, MotionPreference::Reduced];
    assert_eq!(
        *heard.lock().unwrap(),
        want,
        "read at once, then on a change"
    );
}

fn the_chooser_is_transient_for_the_shell_window() {
    let shell = gtk::Window::new(gtk::WindowType::Toplevel);
    shell.show_all();
    let top = xid(&shell.window().unwrap());
    let dialog = chooser(top, gtk::FileChooserAction::Open);
    gtk::gdk::Display::default().unwrap().sync();
    let over = transient_for(xid(&dialog.window().unwrap()));
    assert_eq!(over, Some(top), "transient for the shell window");
}

#[cfg(target_os = "linux")]
mod adapters;
#[cfg(target_os = "linux")]
#[cfg(target_os = "linux")]
mod file_chooser;
mod page;
#[cfg(target_os = "linux")]
#[cfg(target_os = "linux")]
#[cfg(target_os = "linux")]
mod remembered_place;
mod view;

use std::cell::Cell;
use std::collections::HashMap;
use std::path::PathBuf;
use std::sync::Arc;

use gtk::glib::prelude::ObjectExt as _;
use gtk::glib::{self, Cast as _, Propagation};
use gtk::prelude::{GtkWindowExt as _, WidgetExt as _};
use platform::{FocusChange, InputFocus, PageShape, XlibParent};
use protocol::{ExtensionId, HostId};
use wry::{WebContext, WebView, WebViewBuilder, WebViewBuilderExtUnix, WebViewExtUnix};

use crate::backend::host_config::HostConfig;
use crate::backend::native::linux::gtk_state::adapters::browser_data_dir;
use crate::backend::native::linux::gtk_state::remembered_place::RememberedPlace;
use crate::backend::native::linux::gtk_state::view::live_view::LiveView;
use crate::backend::native::question::Question;
use crate::backend::native::wry_builder::{common_attributes, register_scheme, to_rect};
use crate::error::{Error, Result};
use crate::hosted_page::scheme::ProtocolHandler;
use crate::hosted_page::view::Config;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::Kind;
use crate::hosted_page::view::ParentWindow;
use crate::hosted_page::view::{PageEvent, PageHandler};

#[cfg(target_os = "linux")]
pub(crate) use file_chooser::{chooser, keep_over};

const BROWSER_DIR: &str = "browser";
const NO_PAGE_WINDOW: &str = "the web view got no X11 window of its own";

fn page_window_of(view: &WebView) -> Result<u32> {
    let page_window = view
        .webview()
        .window()
        .and_then(|window| window.downcast::<gdkx11::X11Window>().ok())
        .and_then(|window| u32::try_from(window.xid()).ok());
    page_window.ok_or(Error::UnsupportedParent(NO_PAGE_WINDOW))
}

fn lay_out_if_inside(
    view: &glib::WeakRef<gtk::Widget>,
    focused: Option<&gtk::Widget>,
) {
    let (Some(view), Some(focused)) = (view.upgrade(), focused) else {
        return;
    };
    if focused == &view || !focused.is_ancestor(&view) {
        return;
    }
    view.size_allocate(&view.allocation());
}

fn lay_out_overlays(
    window: &gtk::Window,
    view: &gtk::Widget,
) {
    let view = view.downgrade();
    window.connect_set_focus(move |_, focused| lay_out_if_inside(&view, focused));
}

fn report_pointer(
    view: &WebView,
    on_page: Option<PageHandler>,
) {
    let Some(on_page) = on_page else {
        return;
    };
    let pressed = Arc::clone(&on_page);
    view.webview().connect_button_press_event(move |_, _| {
        pressed(PageEvent::Pressed);
        Propagation::Proceed
    });
    view.webview().connect_motion_notify_event(move |_, event| {
        let (x, y) = event.position();
        on_page(PageEvent::PointerMoved { x, y });
        Propagation::Proceed
    });
}

pub(crate) struct GtkState {
    scheme: String,
    protocol: Arc<dyn ProtocolHandler>,
    data_dir: Option<PathBuf>,
    core_context: WebContext,
    browser_context: WebContext,
    extension_contexts: HashMap<(HostId, ExtensionId, String), WebContext>,
    keyboard: InputFocus,
    shape: PageShape,
    pub(crate) views: HashMap<Id, LiveView>,
}

impl GtkState {
    pub(crate) fn new(
        config: HostConfig,
        (keyboard, shape): (InputFocus, PageShape),
    ) -> Self {
        let core_dir = config.data_dir.as_ref().map(|dir| dir.join("core"));
        let browser_dir = config.data_dir.as_ref().map(|dir| dir.join(BROWSER_DIR));
        Self {
            scheme: config.scheme,
            protocol: config.protocol,
            core_context: WebContext::new(core_dir),
            browser_context: WebContext::new(browser_dir),
            data_dir: config.data_dir,
            extension_contexts: HashMap::new(),
            keyboard,
            shape,
            views: HashMap::new(),
        }
    }

    pub(crate) fn create(
        &mut self,
        id: Id,
        parent: ParentWindow,
        config: &Config,
    ) -> Result<()> {
        let ParentWindow::X11(window) = parent else {
            return Err(Error::UnsupportedParent("a Linux host needs an X11 window"));
        };
        let kind = config.kind.clone();
        let builder = self.builder_for(&kind);
        let view = common_attributes(builder, &id.to_string(), config)
            .build_as_child(&XlibParent::new(window))?;
        page::extension_page::forbid_dns_prefetching(&view, &kind);
        if let Some(color) = config.background {
            view::view_ops::paint_background(&view, color);
        }
        view::view_ops::write_console_when_asked(&view);
        file_chooser::choose_over(&view.webview(), window);
        let wanted = to_rect(config.bounds);
        let window_of_page = view
            .webview()
            .toplevel()
            .and_then(|top| top.downcast::<gtk::Window>().ok());
        if let Some(window_of_page) = window_of_page {
            lay_out_overlays(&window_of_page, view.webview().upcast_ref());
        }
        let page_window = page_window_of(&view)?;
        self.keyboard.follow(page_window)?;
        report_pointer(&view, config.on_page.clone());
        let live = LiveView {
            view,
            kind,
            place: RememberedPlace::new(wanted),
            page_window,
            parent: window,
            shown: Cell::new(config.visibility),
            opacity: Cell::new(1.0),
            hole: Cell::new(None),
            corners: Cell::default(),
        };
        page::page_focus::give_keys([&live], page::page_focus::NOBODY);
        self.views.insert(id, live);
        Ok(())
    }

    pub(crate) fn clear_browsing_data(&mut self) -> Result<()> {
        let open = self.views.values().find(|live| live.kind == Kind::Browser);
        if let Some(live) = open {
            return Ok(live.view.clear_all_browsing_data()?);
        }
        let Some(dir) = self.data_dir.as_ref().map(|dir| dir.join(BROWSER_DIR)) else {
            return Ok(());
        };
        browser_data_dir::remove(&dir)
    }

    pub(crate) fn destroy(
        &mut self,
        id: Id,
    ) -> Result<()> {
        self.views
            .remove(&id)
            .map(drop)
            .ok_or(Error::UnknownWebView(id))
    }

    pub(crate) fn follow_focus(&self) {
        for change in self.keyboard.changes() {
            let (FocusChange::Gained(window) | FocusChange::Lost(window)) = change;
            self.views
                .values()
                .filter(|live| live.page_window == window)
                .for_each(|live| page::page_focus::follow(live, change));
        }
    }

    pub(crate) fn ask(
        &self,
        id: Id,
        script: &str,
        reply: Box<dyn Fn(String) + Send>,
    ) -> Result<()> {
        let question = Question::new(reply);
        Ok(self
            .live(id)?
            .view
            .evaluate_script_with_callback(script, move |text| question.answer(text))?)
    }

    pub(crate) fn live(
        &self,
        id: Id,
    ) -> Result<&LiveView> {
        self.views.get(&id).ok_or(Error::UnknownWebView(id))
    }

    fn builder_for<'a>(
        &'a mut self,
        kind: &Kind,
    ) -> WebViewBuilder<'a> {
        let related = self
            .views
            .values()
            .find(|live| live.kind == Kind::Core && *kind == Kind::Core)
            .map(|live| live.view.webview());
        if let Some(anchor) = related {
            return WebViewBuilder::new().with_related_view(anchor);
        }
        if *kind == Kind::Browser {
            return WebViewBuilder::new_with_web_context(&mut self.browser_context);
        }
        let scheme = self.scheme.clone();
        let protocol = Arc::clone(&self.protocol);
        let context = match kind {
            Kind::Core | Kind::Browser => &mut self.core_context,
            Kind::Extension {
                host,
                extension,
                install,
                ..
            } => {
                let dir = self
                    .data_dir
                    .as_ref()
                    .map(|dir| page::extension_page::data_dir(dir, (host, extension), install));
                self.extension_contexts
                    .entry((host.clone(), extension.clone(), install.clone()))
                    .or_insert_with(|| WebContext::new(dir))
            },
        };
        let needs_scheme = !context.is_custom_protocol_registered(&scheme);
        let builder = WebViewBuilder::new_with_web_context(context);
        if needs_scheme {
            return register_scheme(builder, &scheme, protocol);
        }
        builder
    }
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;
    use std::sync::{Arc, Mutex};
    use std::time::{Duration, Instant};

    use std::cell::Cell;
    use std::rc::Rc;

    use gtk::prelude::{BoxExt as _, ContainerExt as _, GtkSettingsExt as _};
    use platform::MotionPreference;

    use super::*;
    use crate::backend::native::linux::gtk_platform::outlive_webkit;
    use crate::backend::native::linux::surface::desktop_settings::follow_animations;
    use crate::hosted_page::scheme::ProtocolRequest;
    use crate::hosted_page::scheme::ProtocolResponse;
    use crate::hosted_page::scheme::{ProtocolHandler, ProtocolResponder};
    use crate::hosted_page::view::Bounds;
    use crate::hosted_page::view::Color;
    use crate::hosted_page::view::Visibility;
    use crate::test_support::real_infra::x11_windows::{transient_for, xid};
    use crate::test_support::request_bodies::every_kind_of_body_arrives_byte_for_byte;

    const SAVE_PAGE: &str =
        "<script>fetch('crowbar://app/save', { method: 'PUT', body: 'payload' })</script>";
    const PAGE_WAIT: Duration = Duration::from_secs(30);
    const CASES_WAIT: Duration = Duration::from_secs(300);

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
        let (window, parent) = x11_parent();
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
        window.hide();
    }

    fn finished_loading(state: &GtkState) -> bool {
        use webkit2gtk::WebViewExt as _;
        let view = state.live(Id(1)).unwrap().view.webview();
        !view.is_loading() && view.estimated_load_progress() >= 1.0
    }

    fn a_page_answers_the_script_asked_of_it_and_an_unknown_view_is_refused() {
        let mut state = state_serving(Arc::new(Silent));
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

    fn a_script_asked_before_the_page_has_loaded_is_still_answered() {
        let mut state = state_serving(Arc::new(Silent));
        let (_window, parent) = x11_parent();
        let config = config_at("data:text/html,<p>x</p>", rect(0.0, 0.0, 10.0, 10.0));
        state
            .create(Id(1), ParentWindow::X11(parent), &config)
            .unwrap();
        let (sink, answers) = mpsc::channel();
        let reply = Box::new(move |text| sink.send(text).unwrap_or_default());
        state.ask(Id(1), "1+1", reply).unwrap();
        assert_eq!(answers.try_recv().as_deref(), Ok(""));
    }

    type Case = (&'static str, fn());

    const CASES: &[Case] = &[
        (
            "a parent that is not an X11 window",
            a_parent_that_is_not_an_x11_window_is_refused,
        ),
        (
            "the background of a view",
            a_view_shows_the_background_it_is_given,
        ),
        (
            "the body of a page request",
            a_page_request_body_reaches_the_protocol_handler,
        ),
        (
            "every kind of request body",
            every_kind_of_body_arrives_byte_for_byte,
        ),
        (
            "layout on focus inside a view",
            only_focus_inside_the_view_lays_it_out,
        ),
        (
            "the parent of the file chooser",
            the_chooser_is_transient_for_the_shell_window,
        ),
        (
            "the motion preference",
            the_motion_preference_follows_the_animations_setting,
        ),
        (
            "a script asked of a page",
            a_page_answers_the_script_asked_of_it_and_an_unknown_view_is_refused,
        ),
        (
            "a script asked of a page still loading",
            a_script_asked_before_the_page_has_loaded_is_still_answered,
        ),
    ];

    fn run_cases() -> Vec<&'static str> {
        gtk::init().unwrap();
        CASES
            .iter()
            .filter(|(_, case)| std::panic::catch_unwind(case).is_err())
            .map(|(name, _)| *name)
            .collect()
    }

    #[test]
    #[ignore = "needs display"]
    fn live_gtk_web_views() {
        let (sender, report) = mpsc::channel();
        std::thread::spawn(move || {
            sender.send(run_cases()).unwrap();
            outlive_webkit();
        });
        let failed = report.recv_timeout(CASES_WAIT).unwrap();
        assert!(failed.is_empty(), "failed cases: {failed:?}");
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
}

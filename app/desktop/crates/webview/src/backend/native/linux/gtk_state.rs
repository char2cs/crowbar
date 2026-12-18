#[cfg(target_os = "linux")]
mod adapters;
mod page;
#[cfg(target_os = "linux")]
#[cfg(target_os = "linux")]
mod file_chooser;
mod view;
#[cfg(target_os = "linux")]
#[cfg(target_os = "linux")]
#[cfg(target_os = "linux")]
mod remembered_place;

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
use crate::backend::native::linux::gtk_state::view::live_view::LiveView;
use crate::backend::native::linux::gtk_state::remembered_place::RememberedPlace;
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
    pub(crate) fn page_shape(&self) -> &PageShape {
        &self.shape
    }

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
#[path = "gtk_state_test.rs"]
mod tests;

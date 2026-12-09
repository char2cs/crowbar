use std::rc::Rc;
use std::sync::Arc;

use objc2::rc::Retained;
use platform::{AppkitParent, HistoryRefusal, OnPress, PageClip};
use wry::{WebView, WebViewBuilder, WebViewBuilderExtDarwin, WebViewExtMacOS as _};

use crate::backend::native::macos::appkit_platform::AppkitPlatform;
use crate::backend::native::macos::data_store::{BROWSER_STORE, store_identifier};
use crate::backend::native::macos::page::{Page, frame_of, inside};
use crate::backend::native::wry_builder::{common_attributes, register_scheme, to_rect};
use crate::backend::view::view_lifecycle::ViewLifecycle;
use crate::backend::view::view_parent::ViewParent;
use crate::error::{Error, Result};
use crate::view::{Config, Id, Kind, PageEvent, PageHandler, ParentWindow, Placement};

fn appkit_address(parent: ParentWindow) -> Result<usize> {
    let ParentWindow::AppKit(address) = parent else {
        return Err(Error::UnsupportedParent(
            "a macOS host needs an AppKit window",
        ));
    };
    Ok(address)
}

fn shown_view(
    platform: &AppkitPlatform,
    address: usize,
) -> Result<AppkitParent> {
    AppkitParent::find(address, platform.main_thread)
        .ok_or(Error::UnsupportedParent("no open window shows that NSView"))
}

// PLATFORM: macos the shell's pages show the window blur through them; a site keeps its ground.
const fn see_through(kind: &Kind) -> bool {
    !matches!(kind, Kind::Browser)
}

fn builder_for<'a>(
    platform: &'a AppkitPlatform,
    kind: &Kind,
) -> WebViewBuilder<'a> {
    let scheme =
        |builder| register_scheme(builder, &platform.scheme, Arc::clone(&platform.protocol));
    match kind {
        Kind::Core => scheme(WebViewBuilder::new()),
        Kind::Extension(extension) => {
            scheme(WebViewBuilder::new()).with_data_store_identifier(store_identifier(extension))
        },
        // PLATFORM: macos has no custom scheme here, so a browser page cannot reach the pane protocol; the fixed identifier gives it a data store apart from core and every extension.
        Kind::Browser => WebViewBuilder::new().with_data_store_identifier(BROWSER_STORE),
    }
}

fn at_page_points(
    on_page: PageHandler,
    page_point: impl Fn((f64, f64)) -> (f64, f64) + Send + Sync + 'static,
) -> PageHandler {
    Arc::new(move |event| on_page(on_the_page(event, &page_point)))
}

fn on_the_page(
    event: PageEvent,
    page_point: &impl Fn((f64, f64)) -> (f64, f64),
) -> PageEvent {
    let PageEvent::FilesDropped { paths, x, y } = event else {
        return event;
    };
    let (x, y) = page_point((x, y));
    PageEvent::FilesDropped { paths, x, y }
}

fn reporting_presses(on_page: PageHandler) -> OnPress {
    OnPress::new(move || {
        on_page(PageEvent::Pressed);
    })
}

fn refusal_for(
    kind: &Kind,
    view: &WebView,
) -> Result<Option<Retained<HistoryRefusal>>> {
    if *kind == Kind::Browser {
        return Ok(None);
    }
    HistoryRefusal::on(&view.webview())
        .map(Some)
        .ok_or(Error::UnsupportedParent(
            "the page has no navigation delegate",
        ))
}

impl ViewLifecycle for AppkitPlatform {
    fn create(
        &self,
        id: Id,
        parent: ParentWindow,
        config: Config,
    ) -> Result<()> {
        let address = appkit_address(parent)?;
        let view = shown_view(self, address)?;
        let builder = builder_for(self, &config.kind).with_transparent(see_through(&config.kind));
        let id_text = id.to_string();
        let builder = match config.background {
            Some(color) => builder.with_background_color(color.rgba()),
            None => builder,
        };
        let clip = PageClip::within(&view, config.on_page.clone().map(reporting_presses))?;
        clip.set_frame(frame_of(config.bounds));
        let points = clip.drop_points();
        let config = Config {
            on_page: config
                .on_page
                .map(|on_page| at_page_points(on_page, move |at| points.page_point(at))),
            ..config
        };
        let web_view = common_attributes(builder, &id_text, &config)
            .with_bounds(to_rect(inside(Placement::whole(config.bounds))))
            .build_as_child(&clip)?;
        let refusal = refusal_for(&config.kind, &web_view)?;
        let page = Page::new(web_view, clip, refusal);
        page.hold(config.visibility);
        self.views.borrow_mut().insert(id, Rc::new(page));
        self.kinds.borrow_mut().insert(id, config.kind);
        self.last_parent.set(Some(address));
        Ok(())
    }

    fn destroy(
        &self,
        id: Id,
    ) -> Result<()> {
        self.kinds.borrow_mut().remove(&id);
        self.views
            .borrow_mut()
            .remove(&id)
            .map(drop)
            .ok_or(Error::UnknownWebView(id))
    }
}

impl ViewParent for AppkitPlatform {
    fn reparent(
        &self,
        id: Id,
        parent: ParentWindow,
    ) -> Result<()> {
        let address = appkit_address(parent)?;
        let view = shown_view(self, address)?;
        self.page(id)?.clip.move_into(&view);
        self.last_parent.set(Some(address));
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_shell_s_own_pages_are_see_through_and_a_browser_page_is_not() {
        let cases = [
            (Kind::Core, true, "pane pages sit on the pane box"),
            (Kind::Browser, false, "a site expects its own ground"),
        ];
        for (kind, want, why) in cases {
            assert_eq!(see_through(&kind), want, "{why}");
        }
    }

    #[test]
    fn a_drop_is_handed_on_at_its_point_on_the_page_and_other_events_as_they_are() {
        let heard = Arc::new(std::sync::Mutex::new(Vec::new()));
        let kept = Arc::clone(&heard);
        let on_page: PageHandler =
            Arc::new(move |event| kept.lock().map(|mut heard| heard.push(event)).is_ok());
        let handler = at_page_points(on_page, |(x, y)| (x - 40.0, y + 30.0));
        let paths = vec![std::path::PathBuf::from("/tmp/a.rs")];
        let (x, y) = (50.0, -10.0);
        handler(PageEvent::FilesDropped {
            paths: paths.clone(),
            x,
            y,
        });
        handler(PageEvent::Title("t".into()));
        let (x, y) = (10.0, 20.0);
        let want = vec![
            PageEvent::FilesDropped { paths, x, y },
            PageEvent::Title("t".into()),
        ];
        assert_eq!(*heard.lock().unwrap(), want);
    }

    #[test]
    fn a_press_into_the_clip_reaches_the_page_handler_as_a_press() {
        let heard = Arc::new(std::sync::Mutex::new(Vec::new()));
        let kept = Arc::clone(&heard);
        let on_page: PageHandler =
            Arc::new(move |event| kept.lock().map(|mut heard| heard.push(event)).is_ok());
        reporting_presses(on_page).press();
        assert_eq!(*heard.lock().unwrap(), [PageEvent::Pressed]);
    }

    #[test]
    fn only_an_appkit_window_can_be_a_parent() {
        assert!(matches!(appkit_address(ParentWindow::AppKit(7)), Ok(7)));
        let refused = appkit_address(ParentWindow::X11(7));
        assert!(matches!(refused, Err(Error::UnsupportedParent(_))));
    }
}

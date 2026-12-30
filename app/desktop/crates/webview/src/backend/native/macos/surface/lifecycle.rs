use std::rc::Rc;
use std::sync::Arc;

use objc2::rc::Retained;
use platform::{AppkitParent, HistoryRefusal, OnPress, PageClip};
use wry::{WebView, WebViewExtMacOS as _};

use crate::backend::native::kind_builder::builder_for;
use crate::backend::native::macos::appkit_platform::AppkitPlatform;
use crate::backend::native::macos::surface::page::Page;
use crate::backend::native::wry_builder::{common_attributes, to_rect};
use crate::backend::view_driver::view_lifecycle::ViewLifecycle;
use crate::backend::view_driver::view_parent::ViewParent;
use crate::error::{Error, Result};
use crate::hosted_page::view::{Config, Id, Kind, PageEvent, PageHandler, ParentWindow, Placement};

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
        let builder = builder_for((&self.scheme, &self.protocol), &config);
        let id_text = id.to_string();
        let clip = PageClip::within(&view, config.on_page.clone().map(reporting_presses))?;
        clip.set_frame(config.bounds.sides());
        let points = clip.drop_points();
        let config = Config {
            on_page: config
                .on_page
                .map(|on_page| at_page_points(on_page, move |at| points.page_point(at))),
            ..config
        };
        let web_view = common_attributes(builder, &id_text, &config)
            .with_bounds(to_rect(Placement::whole(config.bounds).page_in_clip()))
            .build_as_child(&clip)?;
        clip.report_keys();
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
        const CASES: [(ParentWindow, Option<usize>); 3] = [
            (ParentWindow::AppKit(7), Some(7)),
            (ParentWindow::X11(7), None),
            (ParentWindow::UiKit(7), None),
        ];
        for (parent, want) in CASES {
            assert_eq!(appkit_address(parent).ok(), want, "{parent:?}");
        }
    }
}

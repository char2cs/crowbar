use std::cell::{Cell, RefCell};
use std::collections::HashMap;
use std::rc::Rc;
use std::sync::Arc;

use objc2_foundation::MainThreadMarker;

use crate::backend::desktop::color_scheme::ColorScheme;
use crate::backend::host_config::HostConfig;
use crate::backend::native::macos::surface::page::{Page, frame_of, inside};
use crate::backend::native::question::Question;
use crate::backend::native::wry_builder::to_rect;
use crate::backend::platform::Platform;
use crate::backend::view_driver::page_control::PageControl;
use crate::backend::view_driver::view_cutout::ViewCutout;
use crate::backend::view_driver::view_focus::ViewFocus;
use crate::backend::view_driver::view_layout::ViewLayout;
use crate::backend::view_driver::view_probe::ViewProbe;
use crate::error::{Error, Result};
use crate::hosted_page::scheme::ProtocolHandler;
use crate::hosted_page::view::Bounds;
use crate::hosted_page::view::Color;
use crate::hosted_page::view::Corners;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::Kind;
use crate::hosted_page::view::Placement;
use crate::hosted_page::view::Visibility;

pub(crate) struct AppkitPlatform {
    pub(crate) scheme: String,
    pub(crate) protocol: Arc<dyn ProtocolHandler>,
    pub(crate) views: RefCell<HashMap<Id, Rc<Page>>>,
    pub(crate) kinds: RefCell<HashMap<Id, Kind>>,
    pub(crate) last_parent: Cell<Option<usize>>,
    pub(crate) widget_scheme: Cell<Option<ColorScheme>>,
    pub(crate) main_thread: MainThreadMarker,
}

impl AppkitPlatform {
    pub(crate) fn start(config: HostConfig) -> Result<Self> {
        let main_thread = MainThreadMarker::new().ok_or(Error::NotMainThread)?;
        Ok(Self {
            scheme: config.scheme,
            protocol: config.protocol,
            views: RefCell::new(HashMap::new()),
            kinds: RefCell::new(HashMap::new()),
            last_parent: Cell::new(None),
            widget_scheme: Cell::new(None),
            main_thread,
        })
    }

    pub(crate) fn page(
        &self,
        id: Id,
    ) -> Result<Rc<Page>> {
        self.views
            .borrow()
            .get(&id)
            .cloned()
            .ok_or(Error::UnknownWebView(id))
    }
}

impl ViewLayout for AppkitPlatform {
    fn place(
        &self,
        id: Id,
        placement: Placement,
    ) -> Result<()> {
        let page = self.page(id)?;
        page.clip.set_frame(frame_of(placement.clip));
        page.clip.set_opacity(placement.opacity);
        Ok(page.view.set_bounds(to_rect(inside(placement)))?)
    }

    fn set_visibility(
        &self,
        id: Id,
        visibility: Visibility,
    ) -> Result<()> {
        let page = self.page(id)?;
        let shown = visibility == Visibility::Shown;
        page.hold(visibility);
        Ok(page.view.set_visible(shown)?)
    }

    fn set_background(
        &self,
        id: Id,
        color: Color,
    ) -> Result<()> {
        Ok(self.page(id)?.view.set_background_color(color.rgba())?)
    }
}

impl PageControl for AppkitPlatform {
    fn eval(
        &self,
        id: Id,
        script: &str,
    ) -> Result<()> {
        Ok(self.page(id)?.view.evaluate_script(script)?)
    }

    fn navigate(
        &self,
        id: Id,
        url: &str,
    ) -> Result<()> {
        Ok(self.page(id)?.view.load_url(url)?)
    }
}

impl ViewProbe for AppkitPlatform {
    fn ask(
        &self,
        id: Id,
        script: &str,
        reply: Box<dyn Fn(String) + Send>,
    ) -> Result<()> {
        let page = self.page(id)?;
        let question = Question::new(reply);
        Ok(page
            .view
            .evaluate_script_with_callback(script, move |text| question.answer(text))?)
    }
}

impl Platform for AppkitPlatform {}

impl ViewCutout for AppkitPlatform {
    fn set_cutout(
        &self,
        id: Id,
        hole: Option<Bounds>,
    ) -> Result<()> {
        self.page(id)?.set_hole(hole);
        Ok(())
    }

    fn set_corners(
        &self,
        id: Id,
        corners: Corners,
    ) -> Result<()> {
        self.page(id)?.set_corners(corners);
        Ok(())
    }
}

impl ViewFocus for AppkitPlatform {
    fn focus(
        &self,
        id: Id,
    ) -> Result<()> {
        Ok(self.page(id)?.view.focus()?)
    }

    fn focus_parent(
        &self,
        id: Id,
    ) -> Result<()> {
        self.page(id)?.clip.hand_keys_to_parent();
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::hosted_page::scheme::ProtocolRequest;
    use crate::hosted_page::scheme::ProtocolResponder;

    struct Silent;

    impl ProtocolHandler for Silent {
        fn handle(
            &self,
            _request: ProtocolRequest,
            _respond: ProtocolResponder,
        ) {
        }
    }

    #[test]
    fn a_backend_cannot_start_off_the_main_thread() {
        let config = HostConfig {
            scheme: "crowbar".into(),
            protocol: Arc::new(Silent),
            data_dir: None,
        };
        let started = std::thread::spawn(move || AppkitPlatform::start(config).map(drop))
            .join()
            .unwrap();
        assert!(matches!(started, Err(Error::NotMainThread)), "refused");
    }
}

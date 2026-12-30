use platform::KeyboardMotion;

use crate::backend::native::ios::page::{clockwise, place_of};
use crate::backend::native::ios::uikit_platform::UikitPlatform;
use crate::backend::view_driver::page_control::PageControl;
use crate::backend::view_driver::view_cutout::ViewCutout;
use crate::backend::view_driver::view_focus::ViewFocus;
use crate::backend::view_driver::view_layout::ViewLayout;
use crate::backend::view_driver::view_probe::ViewProbe;
use crate::backend::view_driver::view_slide::ViewSlide;
use crate::error::{Error, Result};
use crate::hosted_page::view::{Bounds, Color, Corners, Id, Placement, Visibility};

impl ViewLayout for UikitPlatform {
    fn place(
        &self,
        id: Id,
        placement: Placement,
    ) -> Result<()> {
        let page = self.page(id)?;
        page.frame.place(place_of(placement));
        page.frame.set_opacity(placement.opacity);
        Ok(())
    }

    fn set_visibility(
        &self,
        id: Id,
        visibility: Visibility,
    ) -> Result<()> {
        let page = self.page(id)?;
        page.hold(visibility);
        Ok(page.view.set_visible(visibility == Visibility::Shown)?)
    }

    fn set_background(
        &self,
        id: Id,
        color: Color,
    ) -> Result<()> {
        Ok(self.page(id)?.view.set_background_color(color.rgba())?)
    }
}

impl ViewSlide for UikitPlatform {
    fn darken(
        &self,
        id: Id,
        amount: f32,
    ) -> Result<()> {
        self.page(id)?.frame.darken(amount);
        Ok(())
    }

    fn place_with_keyboard(
        &self,
        id: Id,
        placement: Placement,
        motion: KeyboardMotion,
    ) -> Result<()> {
        let page = self.page(id)?;
        page.frame.place_with_keyboard(place_of(placement), motion);
        Ok(())
    }
}

impl ViewCutout for UikitPlatform {
    fn set_cutout(
        &self,
        id: Id,
        hole: Option<Bounds>,
    ) -> Result<()> {
        self.page(id)?;
        if hole.is_some() {
            return Err(Error::Unsupported("a hole in a page"));
        }
        Ok(())
    }

    fn set_corners(
        &self,
        id: Id,
        corners: Corners,
    ) -> Result<()> {
        self.page(id)?.frame.round(clockwise(corners));
        Ok(())
    }
}

impl PageControl for UikitPlatform {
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

    fn zoom(
        &self,
        id: Id,
        factor: f64,
    ) -> Result<()> {
        Ok(self.page(id)?.view.zoom(factor)?)
    }
}

impl ViewProbe for UikitPlatform {
    fn ask(
        &self,
        id: Id,
        script: &str,
        reply: Box<dyn Fn(String) + Send>,
    ) -> Result<()> {
        let page = self.page(id)?;
        Ok(page.view.evaluate_script_with_callback(script, reply)?)
    }
}

impl ViewFocus for UikitPlatform {
    fn focus(
        &self,
        id: Id,
    ) -> Result<()> {
        self.page(id)?.frame.take_keyboard();
        Ok(())
    }

    fn focus_parent(
        &self,
        id: Id,
    ) -> Result<()> {
        self.page(id)?.frame.let_keyboard_go();
        Ok(())
    }
}

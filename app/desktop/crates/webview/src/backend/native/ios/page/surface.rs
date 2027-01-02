use platform::{CardSide, KeyboardMotion, Touches};

use crate::backend::native::ios::page::{clockwise, place_of};
use crate::backend::native::ios::uikit_platform::UikitPlatform;
use crate::backend::view_driver::view_cutout::ViewCutout;
use crate::backend::view_driver::view_layout::ViewLayout;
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
        page.view.set_visible(visibility == Visibility::Shown)?;
        page.load_when_due()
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

    fn lie_under_a_card(
        &self,
        id: Id,
        side: Option<CardSide>,
    ) -> Result<()> {
        self.page(id)?.frame.lie_under_a_card(side);
        Ok(())
    }

    fn set_touches(
        &self,
        id: Id,
        touches: Touches,
    ) -> Result<()> {
        self.page(id)?.frame.set_touches(touches);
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

#[cfg(test)]
mod tests {
    use super::*;
    use crate::backend::native::ios::test_support::without_pages;

    #[test]
    fn a_page_that_is_gone_is_neither_placed_nor_shown() {
        let platform = without_pages();
        let bounds = Bounds {
            x: 0.0,
            y: 116.0,
            width: 393.0,
            height: 700.0,
        };
        let placement = Placement::whole(bounds);
        let motion = KeyboardMotion {
            seconds: 0.25,
            curve: 7,
        };
        let id = Id(4);
        let answers = [
            platform.place(id, placement),
            platform.place_with_keyboard(id, placement, motion),
            platform.darken(id, 0.2),
            platform.lie_under_a_card(id, Some(CardSide::Right)),
            platform.set_touches(id, Touches::LetThrough),
            platform.set_visibility(id, Visibility::Shown),
            platform.set_corners(id, Corners::default()),
            platform.set_cutout(id, Some(bounds)),
        ];
        for answer in answers {
            assert!(matches!(answer, Err(Error::UnknownWebView(Id(4)))));
        }
    }
}

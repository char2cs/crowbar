use platform::KeyboardMotion;

use crate::error::{Error, Result};
use crate::hosted_page::view::Id;
use crate::hosted_page::view::Placement;

pub trait ViewSlide {
    fn darken(
        &self,
        _id: Id,
        _amount: f32,
    ) -> Result<()> {
        Err(Error::Unsupported("darkening a page"))
    }

    fn place_with_keyboard(
        &self,
        _id: Id,
        _placement: Placement,
        _motion: KeyboardMotion,
    ) -> Result<()> {
        Err(Error::Unsupported("moving a page with the keyboard"))
    }
}

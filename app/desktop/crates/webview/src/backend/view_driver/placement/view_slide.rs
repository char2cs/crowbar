use platform::{CardSide, KeyboardMotion, Touches};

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

    fn lie_under_a_card(
        &self,
        _id: Id,
        _side: Option<CardSide>,
    ) -> Result<()> {
        Err(Error::Unsupported("the shadow of another page"))
    }

    fn set_touches(
        &self,
        _id: Id,
        _touches: Touches,
    ) -> Result<()> {
        Err(Error::Unsupported("letting touches through a page"))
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

#[cfg(test)]
mod tests {
    use super::*;
    use crate::hosted_page::view::Bounds;

    struct Desktop;

    impl ViewSlide for Desktop {}

    #[test]
    fn a_desktop_says_that_its_pages_do_not_slide() {
        let bounds = Bounds {
            x: 0.0,
            y: 0.0,
            width: 1.0,
            height: 1.0,
        };
        let motion = KeyboardMotion {
            seconds: 0.25,
            curve: 7,
        };
        let answers = [
            Desktop.darken(Id(1), 0.2),
            Desktop.lie_under_a_card(Id(1), None),
            Desktop.set_touches(Id(1), Touches::LetThrough),
            Desktop.place_with_keyboard(Id(1), Placement::whole(bounds), motion),
        ];
        for answer in answers {
            assert!(matches!(answer, Err(Error::Unsupported(_))));
        }
    }
}

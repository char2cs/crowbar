use platform::{CardSide, KeyboardMotion, Touches};

use crate::backend::mock::call::Call;
use crate::backend::mock::mock_platform::MockPlatform;
use crate::backend::view_driver::view_slide::ViewSlide;
use crate::error::Result;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::Placement;

impl ViewSlide for MockPlatform {
    fn darken(
        &self,
        id: Id,
        amount: f32,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Darken { id, amount });
        Ok(())
    }

    fn lie_under_a_card(
        &self,
        id: Id,
        side: Option<CardSide>,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::LieUnderACard { id, side });
        Ok(())
    }

    fn set_touches(
        &self,
        id: Id,
        touches: Touches,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::SetTouches { id, touches });
        Ok(())
    }

    fn place_with_keyboard(
        &self,
        id: Id,
        placement: Placement,
        motion: KeyboardMotion,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::PlaceWithKeyboard {
            id,
            placement,
            motion,
        });
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::error::Error;

    #[test]
    fn only_a_live_view_follows() {
        let mock = MockPlatform::default();
        let answers = [
            mock.darken(Id(4), 0.2),
            mock.lie_under_a_card(Id(4), Some(CardSide::Right)),
            mock.set_touches(Id(4), Touches::LetThrough),
        ];
        for answer in answers {
            assert!(matches!(answer, Err(Error::UnknownWebView(_))));
        }
        assert_eq!(mock.calls(), []);
    }
}

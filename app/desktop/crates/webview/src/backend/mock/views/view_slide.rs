use platform::KeyboardMotion;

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

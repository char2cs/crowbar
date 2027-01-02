use platform::{CardSide, KeyboardMotion, Touches};

use crate::error::Result;
use crate::hosted_page::host::handle::Handle;
use crate::hosted_page::view::ParentWindow;
use crate::hosted_page::view::Placement;

impl Handle {
    pub fn darken(
        &self,
        amount: f32,
    ) -> Result<()> {
        self.platform.darken(self.id, amount)
    }

    pub fn lie_under_a_card(
        &self,
        side: Option<CardSide>,
    ) -> Result<()> {
        self.platform.lie_under_a_card(self.id, side)
    }

    pub fn set_touches(
        &self,
        touches: Touches,
    ) -> Result<()> {
        self.platform.set_touches(self.id, touches)
    }

    pub fn place_with_keyboard(
        &self,
        placement: Placement,
        motion: KeyboardMotion,
    ) -> Result<()> {
        self.platform
            .place_with_keyboard(self.id, placement, motion)
    }

    pub fn move_to(
        &self,
        parent: ParentWindow,
    ) -> Result<()> {
        self.platform.reparent(self.id, parent)
    }

    pub fn move_window(&self) -> Result<()> {
        self.platform.move_window(self.id)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::backend::Call;
    use crate::hosted_page::view::Bounds;
    use crate::hosted_page::view::Id;
    use crate::test_support::view_fixtures::handle;

    const BOUNDS: Bounds = Bounds {
        x: 0.0,
        y: 116.0,
        width: 393.0,
        height: 700.0,
    };
    const PLACED: Placement = Placement {
        page: BOUNDS,
        clip: BOUNDS,
        opacity: 1.0,
    };
    const KEYBOARD: KeyboardMotion = KeyboardMotion {
        seconds: 0.25,
        curve: 7,
    };

    #[test]
    fn a_view_moved_to_another_window_is_moved_there_and_not_made_again() {
        let (mock, view) = handle();
        let elsewhere = ParentWindow::X11(2);
        view.move_to(elsewhere).unwrap();
        let moved = Call::Reparent {
            id: view.id(),
            parent: elsewhere,
        };
        assert_eq!(mock.calls().last(), Some(&moved), "moved");
        assert_eq!(mock.live_views(), [view.id()], "the same view lives on");
    }

    #[test]
    fn a_view_hands_each_wish_to_its_platform() {
        type Case = (fn(&Handle) -> Result<()>, fn(Id) -> Call);
        const CASES: [Case; 5] = [
            (Handle::move_window, |id| Call::MoveWindow { id }),
            (
                |view| view.darken(0.2),
                |id| Call::Darken { id, amount: 0.2 },
            ),
            (
                |view| view.lie_under_a_card(Some(CardSide::Right)),
                |id| Call::LieUnderACard {
                    id,
                    side: Some(CardSide::Right),
                },
            ),
            (
                |view| view.set_touches(Touches::LetThrough),
                |id| Call::SetTouches {
                    id,
                    touches: Touches::LetThrough,
                },
            ),
            (
                |view| view.place_with_keyboard(PLACED, KEYBOARD),
                |id| Call::PlaceWithKeyboard {
                    id,
                    placement: PLACED,
                    motion: KEYBOARD,
                },
            ),
        ];
        for (wish, call) in CASES {
            let (mock, view) = handle();
            wish(&view).unwrap();
            assert_eq!(mock.calls().last(), Some(&call(view.id())));
        }
    }
}

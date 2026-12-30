use platform::KeyboardMotion;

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
    use crate::test_support::view_fixtures::handle;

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
    fn a_view_asks_the_window_it_sits_in_to_follow_the_pointer() {
        let (mock, view) = handle();
        view.move_window().unwrap();
        let moved = Call::MoveWindow { id: view.id() };
        assert_eq!(mock.calls().last(), Some(&moved));
    }

    #[test]
    fn a_view_under_another_is_darkened_and_moves_with_the_keyboard() {
        let (mock, view) = handle();
        let placement = Placement::whole(Bounds {
            x: 0.0,
            y: 116.0,
            width: 393.0,
            height: 700.0,
        });
        let motion = KeyboardMotion {
            height: 336.0,
            seconds: 0.25,
            curve: 7,
        };
        view.darken(0.2).unwrap();
        view.place_with_keyboard(placement, motion).unwrap();
        let id = view.id();
        let want = [
            Call::Darken { id, amount: 0.2 },
            Call::PlaceWithKeyboard {
                id,
                placement,
                motion,
            },
        ];
        assert_eq!(mock.calls()[mock.calls().len() - 2..], want);
    }
}

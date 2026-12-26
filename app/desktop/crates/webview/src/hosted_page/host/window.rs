use crate::error::Result;
use crate::hosted_page::host::handle::Handle;
use crate::hosted_page::view::ParentWindow;

impl Handle {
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
}

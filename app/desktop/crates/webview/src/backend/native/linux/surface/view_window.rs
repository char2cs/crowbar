use crate::backend::native::linux::gtk_platform::GtkPlatform;
use crate::backend::native::linux::gtk_state::page::page_focus;
use crate::backend::view_driver::view_window::ViewWindow;
use crate::error::Result;
use crate::hosted_page::view::Id;

impl ViewWindow for GtkPlatform {
    fn move_window(
        &self,
        id: Id,
    ) -> Result<()> {
        self.post_logged("move_window", move |state| {
            page_focus::drag_window(state.live(id)?);
            Ok(())
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_window_move_for_an_unknown_view_is_posted_not_answered_with_an_error() {
        let (jobs, _inbox) = async_channel::unbounded();
        let platform = GtkPlatform {
            jobs,
            stopped: None,
        };
        assert!(platform.move_window(Id(9)).is_ok());
    }
}

use crate::backend::mock::call::Call;
use crate::backend::mock::mock_platform::MockPlatform;
use crate::backend::view_driver::view_parent::ViewParent;
use crate::error::{Error, Result};
use crate::hosted_page::view::Id;
use crate::hosted_page::view::ParentWindow;

impl MockPlatform {
    pub fn fail_next_reparent(&self) {
        self.fail_next_reparent.set(true);
    }
}

impl ViewParent for MockPlatform {
    fn reparent(
        &self,
        id: Id,
        parent: ParentWindow,
    ) -> Result<()> {
        self.require_live(id)?;
        if self.fail_next_reparent.replace(false) {
            return Err(Error::HostStopped);
        }
        self.record(Call::Reparent { id, parent });
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_view_the_backend_does_not_hold_is_not_moved() {
        let mock = MockPlatform::default();
        let moved = mock.reparent(Id(9), ParentWindow::X11(2));
        assert!(
            matches!(moved, Err(Error::UnknownWebView(Id(9)))),
            "{moved:?}"
        );
        assert_eq!(mock.calls(), [], "nothing recorded");
    }
}

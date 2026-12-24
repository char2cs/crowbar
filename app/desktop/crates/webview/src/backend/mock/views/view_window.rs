use crate::backend::mock::call::Call;
use crate::backend::mock::mock_platform::MockPlatform;
use crate::backend::view_driver::view_window::ViewWindow;
use crate::error::Result;
use crate::hosted_page::view::Id;

impl ViewWindow for MockPlatform {
    fn move_window(
        &self,
        id: Id,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::MoveWindow { id });
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::error::Error;

    #[test]
    fn only_a_live_view_moves_its_window() {
        let mock = MockPlatform::default();
        assert!(matches!(
            mock.move_window(Id(4)),
            Err(Error::UnknownWebView(_))
        ));
        assert_eq!(mock.calls(), []);
    }
}

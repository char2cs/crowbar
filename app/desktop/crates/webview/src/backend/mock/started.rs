use crate::backend::mock::mock_platform::MockPlatform;
use crate::hosted_page::view::Id;

impl MockPlatform {
    #[must_use]
    pub fn script_of(
        &self,
        id: Id,
    ) -> Option<String> {
        self.started.borrow().get(&id).cloned()
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::backend::view_driver::view_lifecycle::ViewLifecycle as _;
    use crate::hosted_page::view::{Bounds, Config, Kind, ParentWindow, Visibility};

    #[test]
    fn a_view_keeps_the_script_it_was_started_with() {
        let mock = MockPlatform::default();
        let bounds = Bounds {
            x: 0.0,
            y: 0.0,
            width: 1.0,
            height: 1.0,
        };
        let started = Config {
            url: "crowbar://local/".into(),
            bounds,
            kind: Kind::Core,
            visibility: Visibility::Hidden,
            background: None,
            initialization_script: Some("window.token = 7".into()),
            on_ipc: Arc::new(|_| {}),
            on_page: None,
        };
        mock.create(Id(1), ParentWindow::X11(1), started).unwrap();
        assert_eq!(mock.script_of(Id(1)).as_deref(), Some("window.token = 7"));
        assert_eq!(mock.script_of(Id(2)), None);
    }
}

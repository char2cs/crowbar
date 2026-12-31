mod parent;
mod view_slide;
mod view_window;

use crate::backend::desktop::caret_blink::CaretReport;
use crate::backend::desktop::color_scheme::ColorScheme;
use crate::backend::desktop::desktop_settings::DesktopSettings;
use crate::backend::desktop::motion_report::MotionReport;
use crate::backend::mock::call::Call;
use crate::backend::mock::mock_platform::MockPlatform;
use crate::backend::view_driver::browsing_data::BrowsingData;
use crate::backend::view_driver::view_focus::ViewFocus;
use crate::backend::view_driver::view_layout::ViewLayout;
use crate::backend::view_driver::view_lifecycle::ViewLifecycle;
use crate::error::{Error, Result};
use crate::hosted_page::view::Color;
use crate::hosted_page::view::Config;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::ParentWindow;
use crate::hosted_page::view::Placement;
use crate::hosted_page::view::Visibility;

impl ViewLifecycle for MockPlatform {
    fn create(
        &self,
        id: Id,
        parent: ParentWindow,
        config: Config,
    ) -> Result<()> {
        if self.fail_next_create.replace(false) {
            return Err(Error::HostStopped);
        }
        self.record(Call::Create {
            id,
            parent,
            url: config.url,
            kind: config.kind,
            bounds: config.bounds,
            visibility: config.visibility,
            background: config.background,
        });
        self.live.borrow_mut().insert(id, config.on_ipc);
        if let Some(script) = config.initialization_script {
            self.started.borrow_mut().insert(id, script);
        }
        if let Some(on_page) = config.on_page {
            self.pages.borrow_mut().insert(id, on_page);
        }
        Ok(())
    }

    fn destroy(
        &self,
        id: Id,
    ) -> Result<()> {
        self.live
            .borrow_mut()
            .remove(&id)
            .ok_or(Error::UnknownWebView(id))?;
        self.pages.borrow_mut().remove(&id);
        self.record(Call::Destroy { id });
        Ok(())
    }

    fn settle(&self) -> Result<()> {
        self.record(Call::Settle);
        Ok(())
    }
}

impl ViewLayout for MockPlatform {
    fn place(
        &self,
        id: Id,
        placement: Placement,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Place { id, placement });
        Ok(())
    }

    fn set_visibility(
        &self,
        id: Id,
        visibility: Visibility,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::SetVisibility { id, visibility });
        Ok(())
    }

    fn set_background(
        &self,
        id: Id,
        color: Color,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::SetBackground { id, color });
        Ok(())
    }
}

impl ViewFocus for MockPlatform {
    fn focus(
        &self,
        id: Id,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::Focus { id });
        Ok(())
    }

    fn focus_parent(
        &self,
        id: Id,
    ) -> Result<()> {
        self.require_live(id)?;
        self.record(Call::FocusParent { id });
        Ok(())
    }
}

impl BrowsingData for MockPlatform {
    fn clear_browsing_data(&self) -> Result<()> {
        self.record(Call::ClearBrowsingData);
        Ok(())
    }
}

impl DesktopSettings for MockPlatform {
    fn follow_caret(
        &self,
        _report: CaretReport,
    ) -> Result<()> {
        self.record(Call::FollowCaret);
        Ok(())
    }

    fn follow_motion(
        &self,
        _report: MotionReport,
    ) -> Result<()> {
        self.record(Call::FollowMotion);
        Ok(())
    }

    fn draw_widgets_in(
        &self,
        scheme: ColorScheme,
    ) -> Result<()> {
        self.record(Call::DrawWidgetsIn { scheme });
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::hosted_page::view::Bounds;
    use crate::hosted_page::view::Kind;

    fn config() -> Config {
        let bounds = Bounds {
            x: 0.0,
            y: 0.0,
            width: 10.0,
            height: 10.0,
        };
        Config {
            url: "crowbar://local/".into(),
            bounds,
            kind: Kind::Core,
            visibility: Visibility::Shown,
            background: None,
            initialization_script: None,
            on_ipc: Arc::new(|_| {}),
            on_page: None,
        }
    }

    fn kind_of(call: &Call) -> &'static str {
        match call {
            Call::Create { .. } => "create",
            Call::Focus { .. } => "focus",
            Call::FocusParent { .. } => "focus_parent",
            Call::ClearBrowsingData => "clear",
            Call::FollowCaret => "follow_caret",
            Call::FollowMotion => "follow_motion",
            Call::Destroy { .. } => "destroy",
            _ => "other",
        }
    }

    #[test]
    fn views_are_created_laid_out_focused_and_destroyed_in_order() {
        let mock = MockPlatform::default();
        let id = Id(1);
        mock.create(id, ParentWindow::X11(9), config()).unwrap();
        mock.focus(id).unwrap();
        mock.focus_parent(id).unwrap();
        mock.clear_browsing_data().unwrap();
        mock.follow_caret(Arc::new(|_| ())).unwrap();
        mock.follow_motion(Arc::new(|_| ())).unwrap();
        mock.destroy(id).unwrap();
        let kinds: Vec<&str> = mock.calls().iter().map(kind_of).collect();
        assert_eq!(
            kinds,
            [
                "create",
                "focus",
                "focus_parent",
                "clear",
                "follow_caret",
                "follow_motion",
                "destroy"
            ],
            "order"
        );
    }
}

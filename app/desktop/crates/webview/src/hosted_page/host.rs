mod desktop;
mod handle;
mod page;
mod window;

pub use desktop::Desktop;
pub use handle::Handle;

use std::cell::Cell;
use std::rc::Rc;

use raw_window_handle::HasWindowHandle;

use crate::backend::HostConfig;
use crate::backend::Platform;
use crate::error::Result;
use crate::hosted_page::view::Config;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::ParentWindow;

pub struct Host {
    platform: Rc<dyn Platform>,
    next_id: Cell<u64>,
}

impl std::fmt::Debug for Host {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("Host").finish_non_exhaustive()
    }
}

impl Host {
    pub fn native(config: HostConfig) -> Result<Self> {
        Ok(Self::with_platform(start_native(config)?))
    }

    #[must_use]
    pub fn with_platform(platform: Rc<dyn Platform>) -> Self {
        Self {
            platform,
            next_id: Cell::new(0),
        }
    }

    pub fn clear_browsing_data(&self) -> Result<()> {
        self.platform.clear_browsing_data()
    }

    pub fn follow_caret(
        &self,
        report: crate::backend::CaretReport,
    ) -> Result<()> {
        self.platform.follow_caret(report)
    }

    pub fn follow_motion(
        &self,
        report: crate::backend::MotionReport,
    ) -> Result<()> {
        self.platform.follow_motion(report)
    }

    #[must_use]
    pub fn desktop(&self) -> Desktop {
        Desktop::new(Rc::clone(&self.platform))
    }

    pub fn settle(&self) -> Result<()> {
        self.platform.settle()
    }

    pub fn create(
        &self,
        window: &impl HasWindowHandle,
        config: Config,
    ) -> Result<Handle> {
        let parent = ParentWindow::from_window(window)?;
        self.create_in(parent, config)
    }

    pub fn create_in(
        &self,
        parent: ParentWindow,
        config: Config,
    ) -> Result<Handle> {
        let id = Id(self.next_id.get());
        self.next_id.set(id.0 + 1);
        self.platform.create(id, parent, config)?;
        Ok(Handle::new(Rc::clone(&self.platform), id))
    }
}

#[cfg(not(any(target_os = "linux", target_os = "macos", target_os = "ios")))]
compile_error!("webview hosts web views on Linux, macOS and iOS only");

#[cfg(target_os = "linux")]
fn start_native(config: HostConfig) -> Result<Rc<dyn Platform>> {
    Ok(Rc::new(crate::backend::GtkPlatform::start(config)?))
}

#[cfg(target_os = "macos")]
fn start_native(config: HostConfig) -> Result<Rc<dyn Platform>> {
    Ok(Rc::new(crate::backend::AppkitPlatform::start(config)?))
}

#[cfg(target_os = "ios")]
fn start_native(config: HostConfig) -> Result<Rc<dyn Platform>> {
    Ok(Rc::new(crate::backend::UikitPlatform::start(config)?))
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::backend::Call;
    use crate::backend::MockPlatform;
    use crate::hosted_page::view::Bounds;
    use crate::hosted_page::view::Kind;
    use crate::hosted_page::view::Visibility;

    fn rect(
        x: f64,
        y: f64,
        width: f64,
        height: f64,
    ) -> Bounds {
        Bounds {
            x,
            y,
            width,
            height,
        }
    }

    fn config(kind: Kind) -> Config {
        Config {
            url: "crowbar://local/".into(),
            bounds: rect(1.0, 2.0, 3.0, 4.0),
            kind,
            visibility: Visibility::Hidden,
            background: None,
            initialization_script: None,
            on_ipc: Arc::new(|_| {}),
            on_page: None,
        }
    }

    #[test]
    fn every_view_gets_a_fresh_id() {
        let mock = Rc::new(MockPlatform::default());
        let host = Host::with_platform(Rc::<MockPlatform>::clone(&mock));
        let a = host
            .create_in(ParentWindow::X11(7), config(Kind::Core))
            .unwrap();
        let b = host
            .create_in(ParentWindow::X11(7), config(Kind::Core))
            .unwrap();
        assert_ne!(a.id(), b.id(), "ids differ");
        assert_eq!(mock.live_views().len(), 2, "both alive");
    }

    #[test]
    fn a_failed_create_registers_nothing() {
        let mock = Rc::new(MockPlatform::default());
        let host = Host::with_platform(Rc::<MockPlatform>::clone(&mock));
        mock.fail_next_create();
        assert!(
            host.create_in(ParentWindow::X11(7), config(Kind::Core))
                .is_err(),
            "fails"
        );
        assert!(
            mock.calls().is_empty() && mock.live_views().is_empty(),
            "nothing recorded"
        );
    }

    #[test]
    fn the_background_of_the_config_is_what_the_view_is_created_with() {
        let mock = Rc::new(MockPlatform::default());
        let host = Host::with_platform(Rc::<MockPlatform>::clone(&mock));
        let color = crate::hosted_page::view::Color {
            red: 1,
            green: 2,
            blue: 3,
            alpha: 255,
        };
        let mut with_background = config(Kind::Core);
        with_background.background = Some(color);
        host.create_in(ParentWindow::X11(7), with_background)
            .unwrap();
        assert!(
            matches!(
                mock.calls().first(),
                Some(Call::Create { background: Some(made), .. }) if *made == color
            ),
            "{:?}",
            mock.calls()
        );
    }

    #[test]
    fn clearing_browsing_data_reaches_the_backend() {
        let mock = Rc::new(MockPlatform::default());
        let host = Host::with_platform(Rc::<MockPlatform>::clone(&mock));
        assert!(host.clear_browsing_data().is_ok(), "accepted");
        assert_eq!(mock.calls(), [Call::ClearBrowsingData]);
    }

    #[test]
    fn the_config_reaches_the_backend_unchanged() {
        let git = protocol::ExtensionId::new("git").unwrap();
        let extension = Kind::Extension {
            scheme: "crowbar".into(),
            host: protocol::HostId::new("local").unwrap(),
            extension: git,
            install: "i1".into(),
        };
        let cases = [("core", Kind::Core), ("extension", extension)];
        for (name, kind) in cases {
            let mock = Rc::new(MockPlatform::default());
            let host = Host::with_platform(Rc::<MockPlatform>::clone(&mock));
            let _view = host
                .create_in(ParentWindow::X11(7), config(kind.clone()))
                .unwrap();
            assert!(
                matches!(
                    mock.calls().first(),
                    Some(Call::Create { parent: ParentWindow::X11(7), kind: made, visibility: Visibility::Hidden, .. }) if *made == kind
                ),
                "{name}"
            );
        }
    }
}

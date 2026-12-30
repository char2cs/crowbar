mod desktop;
mod host_config;
#[cfg(feature = "mock")]
mod mock;
pub(crate) mod native;
mod platform;
mod view_driver;

pub use desktop::alert_asking::{AlertAsking, ChosenButton};
pub use desktop::caret_blink::{CaretBlink, CaretReport};
pub use desktop::color_scheme::ColorScheme;
pub use desktop::desktop_settings::DesktopSettings;
pub use desktop::file_choosing::{ChosenFiles, FileChoosing};
pub use desktop::menu_popping::{ChosenEntry, MenuPopping};
pub use desktop::motion_report::MotionReport;
pub use host_config::HostConfig;
#[cfg(feature = "mock")]
pub use mock::{Call, MockPlatform};
#[cfg(target_os = "macos")]
pub(crate) use native::AppkitPlatform;
#[cfg(target_os = "linux")]
pub(crate) use native::GtkPlatform;
#[cfg(target_os = "ios")]
pub(crate) use native::UikitPlatform;
pub use platform::Platform;
pub use view_driver::browsing_data::BrowsingData;
pub use view_driver::page_control::PageControl;
pub use view_driver::view_capture::ViewCapture;
pub use view_driver::view_cutout::ViewCutout;
pub use view_driver::view_focus::ViewFocus;
pub use view_driver::view_layout::ViewLayout;
pub use view_driver::view_lifecycle::ViewLifecycle;
pub use view_driver::view_parent::ViewParent;
pub use view_driver::view_probe::ViewProbe;
pub use view_driver::view_slide::ViewSlide;
pub use view_driver::view_window::ViewWindow;

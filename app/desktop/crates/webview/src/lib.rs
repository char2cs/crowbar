mod dialog;
mod backend;
mod error;
mod hosted_page;
#[cfg(test)]
mod test_support;

pub use dialog::alert::{AlertButton, AlertRequest, AlertRole};
pub use backend::{
    AlertAsking, BrowsingData, CaretBlink, CaretReport, ChosenButton, ChosenEntry, ChosenFiles,
    ColorScheme, DesktopSettings, FileChoosing, HostConfig, MenuPopping, MotionReport, PageControl,
    Platform, ViewCapture, ViewCutout, ViewFocus, ViewLayout, ViewLifecycle, ViewProbe,
};
pub use dialog::chooser::{ChoiceKind, FileChoice, FileFilter};
pub use error::{Error, Result};
pub use hosted_page::host::{Desktop, Handle, Host};
pub use dialog::menu::{MenuEdge, MenuEntry, MenuRequest};
pub use platform::MotionPreference;
pub use hosted_page::scheme::{ProtocolHandler, ProtocolRequest, ProtocolResponder, ProtocolResponse};
pub use hosted_page::view::{
    Bounds, Color, Config, Corners, Id, IpcHandler, Kind, PageEvent, PageHandler, ParentWindow,
    Placement, Snapshot, Visibility,
};

#[cfg(feature = "mock")]
pub use backend::Call;
#[cfg(feature = "mock")]
pub use backend::MockPlatform;

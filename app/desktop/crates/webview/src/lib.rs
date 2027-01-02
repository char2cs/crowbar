mod backend;
mod dialog;
mod error;
mod hosted_page;
#[cfg(test)]
mod test_support;

pub use backend::{
    AlertAsking, BrowsingData, CaretBlink, CaretReport, ChosenButton, ChosenEntry, ChosenFiles,
    ColorScheme, DesktopSettings, FileChoosing, HostConfig, MenuPopping, MotionReport, PageControl,
    Platform, ViewCapture, ViewCutout, ViewFocus, ViewLayout, ViewLifecycle, ViewParent, ViewProbe,
    ViewSlide, ViewWindow,
};
pub use dialog::alert::{AlertButton, AlertRequest, AlertRole};
pub use dialog::chooser::{ChoiceKind, FileChoice, FileFilter};
pub use dialog::menu::{MenuEdge, MenuEntry, MenuRequest};
pub use error::{Error, Result};
pub use hosted_page::host::{Desktop, Handle, Host};
pub use hosted_page::scheme::{
    ProtocolHandler, ProtocolRequest, ProtocolResponder, ProtocolResponse,
};
pub use hosted_page::view::{
    Bounds, Color, Config, Corners, Id, IpcHandler, Kind, PageEvent, PageHandler, ParentWindow,
    Placement, Snapshot, Visibility,
};
pub use platform::{CardSide, KeyboardMotion, MotionPreference, Touches};

#[cfg(feature = "mock")]
pub use backend::Call;
#[cfg(feature = "mock")]
pub use backend::MockPlatform;

mod desktop;
mod error;
mod launch;
mod link_target;
#[cfg(target_os = "linux")]
mod linux;
#[cfg(target_os = "macos")]
mod macos;
mod motion_preference;
mod platform;
mod scroll_phase;
mod scroll_sample;
mod scroll_verdict;

pub use error::Error;
#[cfg(target_os = "linux")]
pub use linux::{
    Card, FloatPlacer, FocusChange, InputFocus, KeyMap, PageCut, PageShape, ProcessExit, Rounded,
    UsKey, XdndProxy, XlibParent, force_x11,
};
#[cfg(target_os = "macos")]
pub use macos::{
    AppkitParent, ClipShape, ContextMenu, Frost, HistoryRefusal, MenuRow, PageClip, PagePixels,
    PictureTaken, ProcessExit, ScrollMonitor, alignment_tick, follow_motion, frost_window,
    on_next_turn,
};
pub use motion_preference::MotionPreference;
pub use platform::{follow_link, open_external, open_path, reveal_in_file_manager};
pub use scroll_phase::ScrollPhase;
pub use scroll_sample::ScrollSample;
pub use scroll_verdict::ScrollVerdict;

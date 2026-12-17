mod card;
#[cfg(any(target_os = "macos", target_os = "linux"))]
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
mod scroll;

pub use card::Card;
pub use error::Error;
#[cfg(target_os = "linux")]
pub use linux::{
    FloatPlacer, FocusChange, InputFocus, KeyMap, PageCut, PageParent, PageShape, ProcessExit,
    Rounded, UsKey, XdndProxy, XlibParent, force_x11, move_with_pointer, picture_in_picture,
};
#[cfg(target_os = "macos")]
pub use macos::{
    AppkitParent, ClipShape, ContextMenu, DropPoints, FloatPlacer, Frost, HistoryRefusal, MenuRow,
    OnPress, PageClip, PagePixels, PictureTaken, ProcessExit, ScrollMonitor, alignment_tick,
    draw_continuous_corners, follow_motion, frost_window, on_main_thread, on_next_turn,
    picture_in_picture,
};
#[cfg(all(target_os = "macos", feature = "appkit-probe"))]
pub use macos::{DragProbe, file_drag_target, web_page};
pub use motion_preference::MotionPreference;
pub use platform::{follow_link, open_external, open_path, reveal_in_file_manager};
pub use scroll::{ScrollPhase, ScrollSample, ScrollVerdict};

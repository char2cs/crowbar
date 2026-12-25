mod error;
mod intent;
#[cfg(target_os = "linux")]
mod linux;
#[cfg(target_os = "macos")]
mod macos;
mod platform;

pub use error::Error;
pub use intent::card::Card;
pub use intent::motion_preference::MotionPreference;
pub use intent::scroll::{ScrollPhase, ScrollSample, ScrollVerdict};
#[cfg(target_os = "linux")]
pub use linux::{
    FloatPlacer, FocusChange, InputFocus, KeyMap, PageCut, PageParent, PageShape, ProcessExit,
    Rounded, UsKey, XdndProxy, XlibParent, force_x11, move_with_pointer, picture_in_picture,
};
#[cfg(target_os = "macos")]
pub use macos::{
    AppkitParent, ClipShape, CloseWatch, ContextMenu, DropPoints, FloatPlacer, Frost,
    HistoryRefusal, MenuRow, OnPress, OpenPanel, PageClip, PagePixels, PictureTaken, ProcessExit,
    ScrollMonitor, alignment_tick, draw_continuous_corners, follow_motion, frost_window,
    on_main_thread, on_next_turn, open_panel, picture_in_picture,
};
#[cfg(all(target_os = "macos", feature = "appkit-probe"))]
pub use macos::{DragProbe, SwallowingHolder, dismiss_panel, file_drag_target, web_page};
pub use platform::{follow_link, open_external, open_path, reveal_in_file_manager};

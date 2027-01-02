mod error;
mod intent;
#[cfg(target_os = "ios")]
mod ios;
#[cfg(target_os = "linux")]
mod linux;
#[cfg(any(target_os = "macos", target_os = "ios"))]
mod macos;
mod platform;

pub use error::Error;
pub use intent::card::Card;
pub use intent::keyboard::keyboard_kind::KeyboardKind;
pub use intent::keyboard::keyboard_motion::KeyboardMotion;
pub use intent::motion_preference::MotionPreference;
#[cfg(any(target_os = "macos", target_os = "ios"))]
pub use intent::on_press::OnPress;
pub use intent::page::card_side::CardSide;
pub use intent::page::touches::Touches;
pub use intent::scroll::{ScrollPhase, ScrollSample, ScrollVerdict};
#[cfg(target_os = "ios")]
pub use ios::{
    Done, Listener, OnLoad, OnWindow, PageAsks, PageFrame, PageLoad, PagePlace, Shell, Show,
    UikitParent, allow_foreign_gestures, choose_keyboard, device_machine, device_name,
    draw_at_full_rate, draw_in_step, finds_frame_end, finds_frame_timer, finds_gestures,
    finds_text_field, finds_touches, follow_motion, lay_ground, let_fields_choose_the_keyboard,
    start, tell_lost_touches,
};
#[cfg(target_os = "linux")]
pub use linux::{
    FloatPlacer, FocusChange, InputFocus, KeyMap, PageCut, PageParent, PageShape, ProcessExit,
    Rounded, UsKey, XdndProxy, XlibParent, force_x11, move_with_pointer, picture_in_picture,
};
#[cfg(any(target_os = "macos", target_os = "ios"))]
pub use macos::apple::{on_main_thread, on_next_turn};
#[cfg(target_os = "macos")]
pub use macos::{
    AppkitParent, ClipShape, CloseWatch, ContextMenu, DropPoints, FloatPlacer, Frost,
    HistoryRefusal, MenuRow, OpenPanel, PageClip, PagePixels, PictureTaken, ProcessExit,
    ScrollMonitor, alignment_tick, draw_continuous_corners, follow_motion, frost_window,
    open_panel, picture_in_picture,
};
#[cfg(all(target_os = "macos", feature = "appkit-probe"))]
pub use macos::{DragProbe, SwallowingHolder, dismiss_panel, file_drag_target, web_page};
#[cfg(any(target_os = "macos", target_os = "linux"))]
pub use platform::file_manager::{open_path, reveal_in_file_manager};
pub use platform::{follow_link, open_external};

#[cfg(target_os = "macos")]
mod context_menu;
#[cfg(target_os = "macos")]
mod corners;
#[cfg(target_os = "macos")]
mod monitor;
#[cfg(target_os = "macos")]
mod page_clip;
pub(crate) mod runtime;
#[cfg(target_os = "macos")]
mod window;

#[cfg(target_os = "macos")]
pub use context_menu::{ContextMenu, MenuRow};
#[cfg(target_os = "macos")]
pub use corners::{ClipShape, draw_continuous_corners};
#[cfg(target_os = "macos")]
pub use monitor::close_watch::CloseWatch;
#[cfg(target_os = "macos")]
pub use monitor::motion_watch::follow_motion;
#[cfg(target_os = "macos")]
pub use monitor::scroll_monitor::ScrollMonitor;
#[cfg(target_os = "macos")]
pub use page_clip::picture::page_pixels::PagePixels;
#[cfg(target_os = "macos")]
pub use page_clip::picture::picture_answer::PictureTaken;
#[cfg(target_os = "macos")]
pub use page_clip::press::history_refusal::HistoryRefusal;
#[cfg(all(target_os = "macos", feature = "appkit-probe"))]
pub use page_clip::{DragProbe, SwallowingHolder, file_drag_target, web_page};
#[cfg(target_os = "macos")]
pub use page_clip::{DropPoints, OnPress, PageClip};
pub use runtime::on_main_thread;
#[cfg(target_os = "macos")]
pub use runtime::process_exit::ProcessExit;
#[cfg(target_os = "macos")]
pub use window::appkit_parent::{AppkitParent, on_next_turn};
#[cfg(target_os = "macos")]
pub use window::float_placer::FloatPlacer;
#[cfg(target_os = "macos")]
pub use window::frost::{Frost, frost_window};
#[cfg(target_os = "macos")]
pub use window::haptic::alignment_tick;
#[cfg(all(target_os = "macos", feature = "appkit-probe"))]
pub use window::open_panel::dismiss_panel;
#[cfg(target_os = "macos")]
pub use window::open_panel::{OpenPanel, open_panel};
#[cfg(target_os = "macos")]
pub use window::picture_in_picture::picture_in_picture;

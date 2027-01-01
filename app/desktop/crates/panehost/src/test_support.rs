mod chat_layout;
#[cfg(target_os = "linux")]
pub(crate) mod display;
pub(crate) mod double;
pub(crate) mod fixture;
mod log_lines;
pub(crate) mod pane_fixture;
mod view_calls;

pub(crate) use chat_layout::chat_layout;
pub(crate) use double::memory_disk::MemoryDisk;
pub(crate) use double::review_tab::review_tab;
pub(crate) use double::revocations::Revocations;
pub(crate) use double::unrecorded::{no_extension_bundles, recorded_extension_bundles};
pub(crate) use fixture::{
    Fixture, WINDOW, blank_config, bounds, browser_at, composing, fixture, frames_sent, instance,
    last_lifecycle, lifecycle_events, pane_type, register, shown, view_ids, window,
};
pub(crate) use log_lines::warnings_of;
pub(crate) use view_calls::view_calls;

#[cfg(target_os = "linux")]
mod linux;
#[cfg(target_os = "macos")]
mod macos;
mod page_lockdown;
mod page_reply;
pub(crate) mod wry_builder;

#[cfg(target_os = "linux")]
pub(crate) use linux::GtkPlatform;
#[cfg(target_os = "macos")]
pub(crate) use macos::AppkitPlatform;

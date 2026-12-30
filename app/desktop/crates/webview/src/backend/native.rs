#[cfg(target_os = "ios")]
mod ios;
#[cfg(any(target_os = "macos", target_os = "ios"))]
mod kind_builder;
#[cfg(target_os = "linux")]
mod linux;
#[cfg(target_os = "macos")]
mod macos;
mod page_lockdown;
mod page_reply;
pub(crate) mod wry_builder;

#[cfg(target_os = "ios")]
pub(crate) use ios::UikitPlatform as NativePlatform;
#[cfg(target_os = "linux")]
pub(crate) use linux::GtkPlatform as NativePlatform;
#[cfg(target_os = "macos")]
pub(crate) use macos::AppkitPlatform as NativePlatform;

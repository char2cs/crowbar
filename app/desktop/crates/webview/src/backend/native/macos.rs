#[cfg(target_os = "macos")]
mod appkit_platform;
#[cfg(target_os = "macos")]
mod browsing_data;
#[cfg(target_os = "macos")]
mod desktop_settings;
#[cfg(target_os = "macos")]
mod dialog;
#[cfg(target_os = "macos")]
mod surface;

#[cfg(target_os = "macos")]
pub(crate) use appkit_platform::AppkitPlatform;

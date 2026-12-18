#[cfg(target_os = "linux")]
mod dialog;
#[cfg(target_os = "linux")]
mod failure;
use failure::bounded_wait;
use failure::failed_create;
mod capture;
#[cfg(target_os = "linux")]
mod gtk_platform;
#[cfg(target_os = "linux")]
mod gtk_state;
#[cfg(target_os = "linux")]
mod surface;

#[cfg(target_os = "linux")]
pub(crate) use gtk_platform::GtkPlatform;

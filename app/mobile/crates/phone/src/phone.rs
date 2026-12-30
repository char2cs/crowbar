pub mod boot;
pub mod cover;

#[cfg(target_os = "ios")]
platform::ios_entry!(boot::start::run);

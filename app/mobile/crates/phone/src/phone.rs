pub mod boot;
pub mod proof;

#[cfg(target_os = "ios")]
platform::ios_entry!(boot::start::run);

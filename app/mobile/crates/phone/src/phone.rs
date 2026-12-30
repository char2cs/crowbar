pub mod boot;

#[cfg(target_os = "ios")]
platform::ios_entry!(boot::start::run);

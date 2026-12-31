pub mod boot;
pub mod cover;
pub mod link;
pub mod panel;
pub mod route;
pub mod shown;
pub mod swift;

#[cfg(target_os = "ios")]
platform::ios_entry!(boot::start::run);

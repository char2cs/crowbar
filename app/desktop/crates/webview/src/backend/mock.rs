#[cfg(feature = "mock")]
mod call;
#[cfg(feature = "mock")]
mod dialog;
#[cfg(feature = "mock")]
mod mock_platform;
#[cfg(feature = "mock")]
mod page;
#[cfg(feature = "mock")]
mod started;
#[cfg(feature = "mock")]
mod views;

#[cfg(feature = "mock")]
pub use call::Call;
#[cfg(feature = "mock")]
pub use mock_platform::MockPlatform;

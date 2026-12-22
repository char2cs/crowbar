mod click_target;
#[cfg(feature = "automation")]
mod click_targets;

pub use click_target::ClickTarget;
#[cfg(feature = "automation")]
pub use click_targets::ClickTargets;

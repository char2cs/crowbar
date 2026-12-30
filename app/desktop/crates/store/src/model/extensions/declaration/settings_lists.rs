mod overview;
mod page;
mod safe_mode;
#[cfg(test)]
mod test_support;

pub(crate) use overview::overview;
pub(crate) use page::{cards, notices, trouble, uninstall};
pub(crate) use safe_mode::safe_mode;

pub(crate) const ENABLED: &str = "enabled";
pub(crate) const REVIEW: &str = "review";
pub(crate) const RESTART: &str = "restart";
pub(crate) const ACCEPT: &str = "accept";
pub(crate) const TURN_ON: &str = "turn-on";
pub(crate) const NEEDS_APPROVAL: &str = "Turn it off, then on again, to approve what it asks for.";
pub(crate) const UNINSTALL: &str = "uninstall";

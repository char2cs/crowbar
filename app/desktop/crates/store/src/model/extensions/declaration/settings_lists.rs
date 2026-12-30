mod overview;
mod page;
mod safe_mode;
#[cfg(test)]
mod test_support;

pub(crate) use overview::overview;
pub(crate) use page::{approval, cards, notices, permissions, trouble, uninstall};
pub(crate) use safe_mode::safe_mode;

pub(crate) const ENABLED: &str = "enabled";
pub(crate) const REVIEW: &str = "review";
pub(crate) const RESTART: &str = "restart";
pub(crate) const ACCEPT: &str = "accept";
pub(crate) const TURN_ON: &str = "turn-on";
pub(crate) const UNINSTALL: &str = "uninstall";
pub(crate) const APPROVE: &str = "approve";
pub(crate) const APPROVE_GRANT: &str = "approve:";
pub(crate) const REVOKE: &str = "revoke";
pub(crate) const PERMISSIONS: &str = "permissions";

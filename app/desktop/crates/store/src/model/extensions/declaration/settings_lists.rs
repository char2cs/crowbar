mod activity;
mod header;
mod overview;
mod permissions;
mod safe_mode;
#[cfg(test)]
mod test_support;

pub(crate) use activity::activity;
pub(crate) use header::header;
pub(crate) use overview::overview;
pub(crate) use permissions::permissions;
pub(crate) use safe_mode::safe_mode;

pub(crate) const ENABLED: &str = "enabled";
pub(crate) const REVIEW: &str = "review";
pub(crate) const RESTART: &str = "restart";
pub(crate) const ACCEPT: &str = "accept";
pub(crate) const UNINSTALL: &str = "uninstall";
pub(crate) const APPROVE: &str = "approve";
pub(crate) const APPROVE_GRANT: &str = "approve:";
pub(crate) const REVOKE: &str = "revoke";

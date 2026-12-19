use crate::crowbar::extension::types::{Denial, Error};

const CONFLICT_REVISION: u64 = (1 << 40) | 7;

pub const IDS: [&str; 10] = [
    "denied-refused",
    "denied-needs-approval",
    "unavailable",
    "invalid",
    "not-found",
    "conflict",
    "timeout",
    "cancelled",
    "failed",
    "full",
];

pub fn for_id(id: &str) -> Option<Error> {
    match id {
        "denied-refused" => Some(Error::Denied(Denial::Refused("no".into()))),
        "denied-needs-approval" => Some(Error::Denied(Denial::NeedsApproval("fs".into()))),
        "unavailable" => Some(Error::Unavailable("u".into())),
        "invalid" => Some(Error::Invalid("i".into())),
        "not-found" => Some(Error::NotFound("n".into())),
        "conflict" => Some(Error::Conflict(CONFLICT_REVISION)),
        "timeout" => Some(Error::Timeout),
        "cancelled" => Some(Error::Cancelled),
        "failed" => Some(Error::Failed("f".into())),
        "full" => Some(Error::Full),
        _ => None,
    }
}

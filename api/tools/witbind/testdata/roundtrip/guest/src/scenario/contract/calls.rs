use crate::check::{Outcome, check};
use crate::crowbar::extension::calls;
use crate::fixture::tool;

const TIMEOUT_MS: u64 = 1 << 40;

pub fn run() -> Outcome {
    check(
        "calls.pending",
        calls::pending(TIMEOUT_MS, &tool::result(), "topic"),
        "wait-1".to_string(),
    )?;
    check(
        "calls.complete",
        calls::complete("wait-1", &tool::result()),
        Ok(()),
    )?;
    check(
        "calls.list",
        calls::list("topic"),
        vec!["wait-1".to_string(), "wait-2".to_string()],
    )?;
    check("calls.fail", calls::fail("wait-1", "why"), Ok(()))
}
